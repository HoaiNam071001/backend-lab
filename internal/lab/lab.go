// Package lab là khung chung cho các thí nghiệm. Mỗi chủ đề đăng ký một hoặc nhiều Experiment;
// server (cmd/labui) chạy chúng và đẩy sự kiện về giao diện.
package lab

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"sync"
	"time"
)

// Param là một tham số số nguyên người dùng chỉnh được trên giao diện.
type Param struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Help    string `json:"help,omitempty"`
	Default int    `json:"default"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
}

// Variant là một cách làm. Kind là "naive" (cách có vấn đề) hoặc "solution" (cách đã sửa).
type Variant struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Help  string `json:"help,omitempty"`
	// Explain là markdown: code rút gọn, vì sao cách này sai hoặc đúng, ưu nhược, khi nào dùng.
	Explain string `json:"explain,omitempty"`
}

// Lesson là phần bài học hiển thị theo từng bước trên giao diện. Mọi trường là markdown.
type Lesson struct {
	Problem   string `json:"problem"`             // vấn đề là gì, ví dụ ngoài đời
	Invariant string `json:"invariant,omitempty"` // điều phải luôn đúng; thí nghiệm kiểm tra điều này
	Compare   string `json:"compare,omitempty"`   // đọc bảng so sánh thế nào
	Takeaways string `json:"takeaways,omitempty"` // chọn cách nào, giới hạn, câu hỏi phỏng vấn
}

// Metric là một số liệu trong kết quả. Bad=true để giao diện tô đỏ.
type Metric struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit,omitempty"`
	Bad   bool    `json:"bad,omitempty"`
}

// Result là kết quả một lần chạy. OK nghĩa là bất biến (invariant) của bài toán còn đúng.
type Result struct {
	OK      bool     `json:"ok"`
	Summary string   `json:"summary"`
	Metrics []Metric `json:"metrics"`
}

// Event là một thông điệp gửi về giao diện.
type Event struct {
	Type   string  `json:"type"` // log | result | error | done
	AtMs   float64 `json:"atMs"`
	Level  string  `json:"level,omitempty"` // info | warn
	Msg    string  `json:"msg,omitempty"`
	Result *Result `json:"result,omitempty"`
}

// Emitter gửi sự kiện, an toàn khi gọi từ nhiều goroutine.
type Emitter struct {
	start time.Time
	mu    sync.Mutex
	send  func(Event)
}

func NewEmitter(send func(Event)) *Emitter {
	return &Emitter{start: time.Now(), send: send}
}

func (e *Emitter) emit(ev Event) {
	ev.AtMs = float64(time.Since(e.start).Microseconds()) / 1000
	e.mu.Lock()
	defer e.mu.Unlock()
	e.send(ev)
}

func (e *Emitter) Log(msg string)           { e.emit(Event{Type: "log", Level: "info", Msg: msg}) }
func (e *Emitter) Logf(f string, a ...any)  { e.Log(fmt.Sprintf(f, a...)) }
func (e *Emitter) Warn(msg string)          { e.emit(Event{Type: "log", Level: "warn", Msg: msg}) }
func (e *Emitter) Warnf(f string, a ...any) { e.Warn(fmt.Sprintf(f, a...)) }
func (e *Emitter) Result(r Result)          { e.emit(Event{Type: "result", Result: &r}) }
func (e *Emitter) Error(err error)          { e.emit(Event{Type: "error", Msg: err.Error()}) }
func (e *Emitter) Done()                    { e.emit(Event{Type: "done"}) }

// Experiment mô tả một thí nghiệm trong một chủ đề.
type Experiment struct {
	Topic       string // ID chủ đề, ví dụ "12"
	ID          string // duy nhất trong chủ đề
	Order       int    // thứ tự trong chủ đề (bài cơ bản trước, mở rộng sau); bằng nhau thì xếp theo ID
	Badge       string // nhãn ngắn trên giao diện, ví dụ "Cơ bản", "Điểm yếu của mutex"
	Title       string
	Description string
	Needs       []string // tên probe cần có, ví dụ "postgres"
	Params      []Param
	Variants    []Variant
	Lesson      *Lesson // không bắt buộc; có thì giao diện kể theo từng bước
	Run         func(ctx context.Context, variant string, params map[string]int, em *Emitter) (Result, error)
}

// ResolveParams lấy giá trị từ get (nil nếu không có), áp mặc định và kẹp trong [Min, Max].
func (e *Experiment) ResolveParams(get func(key string) (int, bool)) map[string]int {
	out := make(map[string]int, len(e.Params))
	for _, p := range e.Params {
		v := p.Default
		if get != nil {
			if x, ok := get(p.Key); ok {
				v = x
			}
		}
		if v < p.Min {
			v = p.Min
		}
		if v > p.Max {
			v = p.Max
		}
		out[p.Key] = v
	}
	return out
}

func (e *Experiment) HasVariant(id string) bool {
	for _, v := range e.Variants {
		if v.ID == id {
			return true
		}
	}
	return false
}

var (
	mu     sync.RWMutex
	exps   = map[string]*Experiment{} // key: topic + "/" + id
	probes = map[string]func(context.Context) error{}
)

// Register được gọi từ init() của package chủ đề.
func Register(e *Experiment) {
	mu.Lock()
	defer mu.Unlock()
	key := e.Topic + "/" + e.ID
	if _, dup := exps[key]; dup {
		panic("lab: experiment đăng ký trùng: " + key)
	}
	if e.Params == nil {
		e.Params = []Param{} // JSON phải là [] chứ không phải null, giao diện duyệt thẳng danh sách này
	}
	exps[key] = e
}

// ByTopic trả các experiment của một chủ đề, theo Order rồi ID.
func ByTopic(topic string) []*Experiment {
	mu.RLock()
	defer mu.RUnlock()
	var out []*Experiment
	for _, e := range exps {
		if e.Topic == topic {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func Get(topic, id string) (*Experiment, bool) {
	mu.RLock()
	defer mu.RUnlock()
	e, ok := exps[topic+"/"+id]
	return e, ok
}

// CountByTopic trả số experiment của mỗi chủ đề.
func CountByTopic() map[string]int {
	mu.RLock()
	defer mu.RUnlock()
	out := map[string]int{}
	for _, e := range exps {
		out[e.Topic]++
	}
	return out
}

// RegisterProbe đăng ký một kiểm tra phụ thuộc bên ngoài (ví dụ Postgres).
func RegisterProbe(name string, fn func(context.Context) error) {
	mu.Lock()
	defer mu.Unlock()
	probes[name] = fn
}

// Probe chạy kiểm tra. Trả lỗi nếu chưa đăng ký hoặc phụ thuộc không dùng được.
func Probe(ctx context.Context, name string) error {
	mu.RLock()
	fn, ok := probes[name]
	mu.RUnlock()
	if !ok {
		return fmt.Errorf("không có probe %q", name)
	}
	return fn(ctx)
}

// ProbeNames trả tên mọi probe đã đăng ký.
func ProbeNames() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, 0, len(probes))
	for n := range probes {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// WithLesson nạp bài học từ thư mục dir trong fsys rồi trả lại e, để dùng ngay trong Register:
//
//	problem.md, invariant.md, compare.md, takeaways.md: các bước chung
//	<variant-id>.md: giải thích từng cách làm
//
// File nào thiếu thì bỏ qua. File có mà đọc lỗi thì panic, vì đây là lỗi lúc build.
func WithLesson(e *Experiment, fsys fs.FS, dir string) *Experiment {
	read := func(name string) string {
		b, err := fs.ReadFile(fsys, path.Join(dir, name+".md"))
		if errors.Is(err, fs.ErrNotExist) {
			return ""
		}
		if err != nil {
			panic(fmt.Sprintf("lab: đọc bài học %s/%s: %v", e.Topic, name, err))
		}
		return string(b)
	}
	e.Lesson = &Lesson{
		Problem:   read("problem"),
		Invariant: read("invariant"),
		Compare:   read("compare"),
		Takeaways: read("takeaways"),
	}
	for i := range e.Variants {
		if x := read(e.Variants[i].ID); x != "" {
			e.Variants[i].Explain = x
		}
	}
	return e
}

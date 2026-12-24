// Package gcalloc: chủ đề 36. Cấp phát ở đâu ra, làm sao bớt, và GC phải trả giá gì cho đống object còn sống.
package gcalloc

import (
	"context"
	"embed"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "36", ID: "concat", Order: 1, Badge: "Cơ bản",
		Title:       "Nối chuỗi trong vòng lặp",
		Description: "Xuất file CSV vài nghìn dòng. File chỉ vài trăm KB, vậy chương trình đã xin bao nhiêu bộ nhớ?",
		Params: []lab.Param{
			{Key: "rows", Label: "Số dòng", Default: 5000, Min: 1000, Max: 30000},
		},
		Variants: []lab.Variant{
			{ID: "plus", Label: "out += dòng", Kind: "naive"},
			{ID: "builder", Label: "strings.Builder", Kind: "solution"},
			{ID: "prealloc", Label: "Xin đủ chỗ từ đầu", Kind: "solution"},
		},
		Run: runConcat,
	}, lessonFS, "lesson/concat"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "36", ID: "escape", Order: 2, Badge: "Escape analysis",
		Title:       "Con trỏ không hề rẻ hơn",
		Description: "Trả về con trỏ để khỏi copy 32 byte. Compiler làm gì với con trỏ đó?",
		Params: []lab.Param{
			{Key: "calls", Label: "Số lần gọi", Default: 1000000, Min: 10000, Max: 10000000},
		},
		Variants: []lab.Variant{
			{ID: "pointer", Label: "Trả về con trỏ", Kind: "naive"},
			{ID: "interface", Label: "Đưa vào tham số any", Kind: "naive"},
			{ID: "value", Label: "Trả về giá trị", Kind: "solution"},
		},
		Run: runEscape,
	}, lessonFS, "lesson/escape"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "36", ID: "live-heap", Order: 3, Badge: "GC",
		Title:       "Cache triệu object làm GC nặng nề",
		Description: "Không cấp phát thêm gì, chỉ để một cache lớn nằm yên trong RAM. Vì sao mỗi lần GC vẫn tốn?",
		Params: []lab.Param{
			{Key: "items", Label: "Số mục trong cache", Default: 1000000, Min: 100000, Max: 3000000},
		},
		Variants: []lab.Variant{
			{ID: "pointers", Label: "Slice con trỏ, mỗi mục có string", Kind: "naive"},
			{ID: "flat", Label: "Slice phẳng, không con trỏ", Kind: "solution"},
		},
		Run: runLiveHeap,
	}, lessonFS, "lesson/live-heap"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

type usage struct {
	bytes, objects uint64
	gcs            uint32
	took           time.Duration
}

// measure chạy fn và đếm bộ nhớ đã xin trong lúc đó (kể cả phần đã được dọn).
func measure(fn func()) usage {
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	t := time.Now()
	fn()
	took := time.Since(t)
	runtime.ReadMemStats(&b)
	return usage{b.TotalAlloc - a.TotalAlloc, b.Mallocs - a.Mallocs, b.NumGC - a.NumGC, took}
}

// ---------- bài 1 ----------

const csvTail = ",Nguyen Van An,2025-11-18,5000000,VND\n"

func buildPlus(ctx context.Context, rows int) string {
	out := ""
	for i := range rows {
		if i%1000 == 0 && ctx.Err() != nil {
			break
		}
		out += strconv.Itoa(i) + csvTail // mỗi lượt: xin chuỗi mới, chép lại toàn bộ chuỗi cũ
	}
	return out
}

func buildBuilder(rows, grow int) string {
	var sb strings.Builder
	sb.Grow(grow)
	var num [20]byte
	for i := range rows {
		sb.Write(strconv.AppendInt(num[:0], int64(i), 10))
		sb.WriteString(csvTail)
	}
	return sb.String()
}

func runConcat(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	rows := p["rows"]
	var out string
	u := measure(func() {
		switch variant {
		case "plus":
			out = buildPlus(ctx, rows)
		case "builder":
			out = buildBuilder(rows, 0)
		default:
			out = buildBuilder(rows, rows*(len(csvTail)+len(strconv.Itoa(rows))))
		}
	})
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	ratio := float64(u.bytes) / float64(len(out))
	em.Logf("File dài %.0f KB, đã xin %.1f MB qua %d lần cấp phát, GC chạy %d lần", float64(len(out))/1024, float64(u.bytes)/(1<<20), u.objects, u.gcs)
	good := ratio <= 10
	summary := fmt.Sprintf("Đúng: xin %.1f lần kích thước file.", ratio)
	if !good {
		summary = fmt.Sprintf("Sai: xin gấp %.0f lần kích thước file, gần hết là chép đi chép lại.", ratio)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "size", Label: "Kích thước file", Value: float64(len(out)) / 1024, Unit: "KB"},
		{Key: "mb", Label: "Bộ nhớ đã xin", Value: float64(u.bytes) / (1 << 20), Unit: "MB", Bad: !good},
		{Key: "allocs", Label: "Số lần cấp phát", Value: float64(u.objects)},
		{Key: "gcs", Label: "Số lần GC", Value: float64(u.gcs)},
		{Key: "ms", Label: "Thời gian", Value: ms(u.took), Unit: "ms", Bad: !good},
	}}, nil
}

// ---------- bài 2 ----------

// money 32 byte: đủ nhỏ để copy còn nhanh hơn một lần xin bộ nhớ.
type money struct {
	units, nanos, fee, tax int64
}

// noinline: giữ đúng ranh giới lời gọi hàm, như khi hàm đủ dài để compiler không chép thân hàm vào chỗ gọi.
//
//go:noinline
func newPointer(i int64) *money { return &money{units: i, nanos: 1, fee: 1, tax: 1} } // còn sống sau khi hàm xong: phải lên heap

//go:noinline
func newValue(i int64) money { return money{units: i, fee: 1} } // copy ra stack của người gọi

//go:noinline
func totalAny(v any) int64 { m := v.(money); return m.units + m.fee }

var sink any // để compiler không chứng minh được giá trị chỉ dùng tại chỗ

//go:noinline
func keep(v any) int64 {
	if v == nil {
		v, sink = sink, v // không bao giờ chạy, nhưng đủ để v phải lên heap
	}
	return totalAny(v)
}

func runEscape(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	calls := p["calls"]
	var sum int64
	u := measure(func() {
		switch variant {
		case "pointer":
			for i := range calls {
				m := newPointer(int64(i))
				sum += m.units + m.fee
			}
		case "interface":
			for i := range calls {
				sum += keep(newValue(int64(i)))
			}
		default:
			for i := range calls {
				m := newValue(int64(i))
				sum += m.units + m.fee
			}
		}
	})
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	perCall := float64(u.objects) / float64(calls)
	em.Logf("%d lần gọi, tổng = %d, %d object trên heap", calls, sum, u.objects)
	good := perCall < 0.01
	summary := "Đúng: không xin heap lần nào, mọi thứ nằm trên stack."
	if !good {
		summary = fmt.Sprintf("Mỗi lần gọi xin heap %.0f lần, %.0f byte.", perCall, float64(u.bytes)/float64(calls))
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "per_call", Label: "Cấp phát mỗi lần gọi", Value: perCall, Bad: !good},
		{Key: "mb", Label: "Bộ nhớ đã xin", Value: float64(u.bytes) / (1 << 20), Unit: "MB", Bad: !good},
		{Key: "ns", Label: "Thời gian mỗi lần gọi", Value: float64(u.took.Nanoseconds()) / float64(calls), Unit: "ns"},
		{Key: "gcs", Label: "Số lần GC", Value: float64(u.gcs)},
	}}, nil
}

// ---------- bài 3 ----------

type userPtr struct {
	name    string // string là con trỏ cộng độ dài
	balance int64
}

type userFlat struct {
	name    [16]byte // tên nằm ngay trong struct
	balance int64
}

func runLiveHeap(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n := p["items"]
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	var ptrs []*userPtr
	var flat []userFlat
	if variant == "pointers" {
		ptrs = make([]*userPtr, n)
		for i := range ptrs {
			ptrs[i] = &userPtr{name: "user-" + strconv.Itoa(i), balance: int64(i)}
		}
	} else {
		flat = make([]userFlat, n)
		for i := range flat {
			copy(flat[i].name[:], strconv.AppendInt(append([]byte(nil), "user-"...), int64(i), 10))
			flat[i].balance = int64(i)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&b)
	objects := max(0, float64(b.HeapObjects)-float64(a.HeapObjects))
	mb := (float64(b.HeapAlloc) - float64(a.HeapAlloc)) / (1 << 20)
	em.Logf("Cache %d mục: %.0f object, %.0f MB. Giờ chạy GC 10 lần mà không cấp phát gì thêm", n, objects, mb)

	const times = 10
	t := time.Now()
	for range times {
		if err := ctx.Err(); err != nil {
			return lab.Result{}, err
		}
		runtime.GC()
	}
	gc := ms(time.Since(t)) / times
	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(flat)

	good := objects < float64(n)/100
	summary := fmt.Sprintf("Đúng: GC chỉ thấy vài khối lớn không có con trỏ, mỗi lần mất %.1f ms.", gc)
	if !good {
		summary = fmt.Sprintf("GC phải đi thăm %.1f triệu object mỗi lần, mất %.1f ms.", objects/1e6, gc)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "objects", Label: "Object còn sống", Value: objects, Bad: !good},
		{Key: "mb", Label: "Bộ nhớ cache chiếm", Value: mb, Unit: "MB"},
		{Key: "gc", Label: "Một lần GC", Value: gc, Unit: "ms", Bad: !good},
	}}, nil
}

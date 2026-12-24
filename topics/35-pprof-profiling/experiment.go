// Package pprofiling: chủ đề 35. Đo trước khi sửa: CPU profile và mutex profile chỉ ra chỗ chậm thật.
package pprofiling

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"regexp"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "35", ID: "cpu", Order: 1, Badge: "CPU profile",
		Title:       "Đoán chỗ chậm, và đoán sai",
		Description: "Job che số điện thoại trong log chạy quá chậm. Nhìn code thì ai cũng có một nghi phạm. Profile nói gì?",
		Params: []lab.Param{
			{Key: "run_ms", Label: "Chạy trong (ms)", Default: 1000, Min: 500, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "original", Label: "Code ban đầu", Kind: "naive"},
			{ID: "guess", Label: "Sửa chỗ mình đoán", Kind: "naive"},
			{ID: "profiled", Label: "Sửa chỗ profile chỉ", Kind: "solution"},
		},
		Run: runCPU,
	}, lessonFS, "lesson/cpu"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "35", ID: "mutex", Order: 2, Badge: "Mutex profile",
		Title:       "CPU rảnh mà vẫn chậm",
		Description: "Cache có một mutex chung. CPU profile gần như trống trơn, nhưng request thì xếp hàng dài.",
		Params: []lab.Param{
			{Key: "workers", Label: "Số request cùng lúc", Default: 16, Min: 8, Max: 200},
			{Key: "load_ms", Label: "Nạp một key từ DB (ms)", Default: 5, Min: 2, Max: 50},
			{Key: "run_ms", Label: "Chạy trong (ms)", Default: 1000, Min: 300, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "lock-wide", Label: "Giữ khóa trong lúc gọi DB", Kind: "naive"},
			{ID: "more-workers", Label: "Tăng gấp 4 số worker", Kind: "naive"},
			{ID: "lock-narrow", Label: "Chỉ khóa lúc đụng vào map", Kind: "solution"},
		},
		Run: runMutex,
	}, lessonFS, "lesson/mutex"))
}

// ---------- bài 1 ----------

const phonePattern = `0[35789]\d{8}`

var phoneRe = regexp.MustCompile(phonePattern)

var logLine = "khach 0912345678 chuyen 5.000.000 thanh cong"

func maskCompileEachTime(line string) string {
	return regexp.MustCompile(phonePattern).ReplaceAllString(line, "**********")
}

func maskShared(line string) string { return phoneRe.ReplaceAllString(line, "**********") }

func prefixSprintf(i int) string { return fmt.Sprintf("[%d] ", i) } // nghi phạm: ai cũng bảo Sprintf chậm

func prefixStrconv(i int) string { return "[" + strconv.Itoa(i) + "] " }

// burn xử lý log liên tục trong dur, trả số dòng mỗi giây.
func burn(ctx context.Context, variant string, dur time.Duration) float64 {
	mask, prefix := maskCompileEachTime, prefixSprintf
	if variant != "original" {
		prefix = prefixStrconv
	}
	if variant == "profiled" {
		mask = maskShared
	}
	var out strings.Builder
	n, start := 0, time.Now()
	for time.Since(start) < dur && ctx.Err() == nil {
		for range 50 {
			out.WriteString(prefix(n))
			out.WriteString(mask(logLine))
			n++
		}
		if out.Len() > 1<<20 {
			out.Reset()
		}
	}
	return float64(n) / time.Since(start).Seconds()
}

func cpuProfile(fn func()) (*profile, error) {
	var buf bytes.Buffer
	if err := pprof.StartCPUProfile(&buf); err != nil {
		return nil, fmt.Errorf("bật CPU profile (mỗi lúc chỉ chạy được một cái): %w", err)
	}
	fn()
	pprof.StopCPUProfile()
	return readProfile(buf.Bytes())
}

func logTop(em *lab.Emitter, title string, p *profile, n int) {
	em.Log(title)
	for _, r := range p.top(n) {
		em.Logf("  %5.1f%%  %s", r.pct, r.name)
	}
}

func runCPU(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	base := burn(ctx, "original", 200*time.Millisecond) // mốc để so, đo ngay trên máy này
	var rate float64
	prof, err := cpuProfile(func() { rate = burn(ctx, variant, time.Duration(p["run_ms"])*time.Millisecond) })
	if err != nil {
		return lab.Result{}, err
	}
	base = (base + burn(ctx, "original", 200*time.Millisecond)) / 2 // đo cả trước và sau, máy bận lên giữa chừng thì đỡ lệch
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	logTop(em, "CPU profile, tính cả hàm con (cum):", prof, 8)
	speedup := rate / base
	good := speedup >= 2
	summary := fmt.Sprintf("Đúng: nhanh gấp %.1f lần ban đầu.", speedup)
	if !good {
		summary = fmt.Sprintf("Chưa ăn thua: %.1f lần so với ban đầu.", speedup)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "rate", Label: "Dòng log mỗi giây", Value: rate, Bad: !good},
		{Key: "speedup", Label: "So với ban đầu", Value: speedup, Unit: "lần", Bad: !good},
		{Key: "compile", Label: "CPU cho regexp.Compile", Value: prof.pct("regexp.Compile"), Unit: "%"},
		{Key: "gc", Label: "CPU cho GC chạy nền", Value: prof.pct(gcWorker), Unit: "%"},
		{Key: "sprintf", Label: "CPU cho fmt.Sprintf", Value: prof.pct("fmt.Sprintf"), Unit: "%"},
	}}, nil
}

// ---------- bài 2 ----------

type cache struct {
	mu   sync.Mutex
	data map[int]int
	load time.Duration
}

func (c *cache) fromDB(key int) int { time.Sleep(c.load); return key * 2 }

func (c *cache) getWide(key int) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.data[key]; ok {
		return v
	}
	v := c.fromDB(key) // cả thế giới đứng chờ câu query này
	c.data[key] = v
	return v
}

func (c *cache) getNarrow(key int) int {
	c.mu.Lock()
	v, ok := c.data[key]
	c.mu.Unlock()
	if ok {
		return v
	}
	v = c.fromDB(key)
	c.mu.Lock()
	c.data[key] = v
	c.mu.Unlock()
	return v
}

func mutexProfile() (*profile, error) {
	var buf bytes.Buffer
	if err := pprof.Lookup("mutex").WriteTo(&buf, 0); err != nil {
		return nil, err
	}
	return readProfile(buf.Bytes())
}

func runMutex(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers := p["workers"]
	if variant == "more-workers" {
		workers *= 4
	}
	dur := time.Duration(p["run_ms"]) * time.Millisecond
	c := &cache{data: map[int]int{}, load: time.Duration(p["load_ms"]) * time.Millisecond}
	get := c.getWide
	if variant == "lock-narrow" {
		get = c.getNarrow
	}

	defer runtime.SetMutexProfileFraction(runtime.SetMutexProfileFraction(1)) // ghi lại mọi lần tranh khóa
	before, err := mutexProfile()
	if err != nil {
		return lab.Result{}, err
	}
	var done, next atomic.Int64
	start := time.Now()
	cpu, err := cpuProfile(func() {
		var wg sync.WaitGroup
		for range workers {
			wg.Go(func() {
				for time.Since(start) < dur && ctx.Err() == nil {
					get(int(next.Add(1))) // mỗi request một key mới, nên lần nào cũng phải nạp
					done.Add(1)
				}
			})
		}
		wg.Wait()
	})
	elapsed := time.Since(start)
	if err != nil {
		return lab.Result{}, err
	}
	after, err := mutexProfile()
	if err != nil {
		return lab.Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	wait := after.since(before)
	cores := float64(cpu.total) / float64(elapsed.Nanoseconds())
	em.Logf("CPU profile: chương trình chỉ dùng %.2f nhân trong %d nhân. Không có gì để xem ở đây", cores, runtime.GOMAXPROCS(0))
	logTop(em, "Mutex profile, ai giữ khóa làm người khác phải chờ:", wait, 4)

	rate := float64(done.Load()) / elapsed.Seconds()
	serial := 1 / c.load.Seconds() // tốc độ nếu mọi request xếp thành một hàng
	good := rate > 3*serial
	summary := fmt.Sprintf("Đúng: %.0f request/s, các lần nạp chạy song song.", rate)
	if !good {
		summary = fmt.Sprintf("Sai: %.0f request/s, bằng đúng một hàng duy nhất, dù có %d worker.", rate, workers)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "rate", Label: "Request mỗi giây", Value: rate, Bad: !good},
		{Key: "cores", Label: "CPU đang dùng", Value: cores, Unit: "nhân"},
		{Key: "wait", Label: "Tổng thời gian chờ khóa", Value: float64(wait.total) / 1e9, Unit: "giây", Bad: !good},
		{Key: "workers", Label: "Số worker", Value: float64(workers)},
	}}, nil
}

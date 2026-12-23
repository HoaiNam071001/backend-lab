// Package goroutineleak: chủ đề 15. Goroutine không bao giờ kết thúc, và cách phát hiện.
package goroutineleak

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strings"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "15", ID: "abandoned-send", Order: 1, Badge: "Cơ bản",
		Title:       "Hết timeout nhưng goroutine vẫn kẹt",
		Description: "Handler gọi dịch vụ chậm trong goroutine, hết timeout thì trả lỗi. Goroutine kia đi đâu?",
		Params: []lab.Param{
			{Key: "requests", Label: "Số request", Default: 1000, Min: 1, Max: 20000},
			{Key: "timeout_ms", Label: "Handler chờ tối đa (ms)", Default: 10, Min: 1, Max: 500},
			{Key: "service_ms", Label: "Dịch vụ trả lời sau (ms)", Default: 50, Min: 1, Max: 1000},
		},
		Variants: []lab.Variant{
			{ID: "unbuffered", Label: "Channel không có bộ đệm", Kind: "naive"},
			{ID: "buffered", Label: "Channel đệm 1", Kind: "solution"},
			{ID: "ctx", Label: "select với ctx.Done()", Kind: "solution"},
		},
		Run: runAbandoned,
	}, lessonFS, "lesson/abandoned-send"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "15", ID: "forgotten-worker", Order: 2, Badge: "Worker nền",
		Title:       "Worker không ai bảo dừng",
		Description: "Mỗi batch bật vài worker đọc từ channel. Batch xong, worker còn đó không?",
		Params: []lab.Param{
			{Key: "batches", Label: "Số batch", Default: 100, Min: 1, Max: 2000},
			{Key: "workers", Label: "Worker mỗi batch", Default: 4, Min: 1, Max: 50},
			{Key: "items", Label: "Việc mỗi batch", Default: 20, Min: 1, Max: 1000},
		},
		Variants: []lab.Variant{
			{ID: "no-close", Label: "Quên đóng channel", Kind: "naive"},
			{ID: "close", Label: "Bên gửi đóng channel", Kind: "solution"},
			{ID: "ctx", Label: "Dừng bằng context", Kind: "solution"},
		},
		Run: runForgotten,
	}, lessonFS, "lesson/forgotten-worker"))
}

// leakReport là kết quả đo sau khi mọi việc hợp lệ đáng lẽ đã xong.
type leakReport struct {
	leaked  int
	stackKB float64
}

// measure chạy fn rồi chờ số goroutine về lại mức ban đầu, tối đa grace. Phần còn dư là rò rỉ.
func measure(em *lab.Emitter, grace time.Duration, fn func()) leakReport {
	debug.FreeOSMemory()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	base := runtime.NumGoroutine()
	em.Logf("Trước: %d goroutine", base)

	fn()

	deadline := time.Now().Add(grace)
	for runtime.NumGoroutine() > base && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	leaked := max(0, runtime.NumGoroutine()-base)
	debug.FreeOSMemory() // GC thu hồi stack của goroutine đã xong, chỉ còn lại phần bị kẹt
	runtime.ReadMemStats(&after)
	em.Logf("Sau khi chờ mọi việc xong: %d goroutine (dư %d)", base+leaked, leaked)
	if leaked > 0 {
		em.Warn("pprof goroutine, nhóm đông nhất:\n" + topStack())
	}
	return leakReport{leaked: leaked, stackKB: max(0, float64(after.StackInuse)-float64(before.StackInuse)) / 1024}
}

// topStack trả nhóm goroutine đông nhất trong profile, giống dòng đầu của
// curl localhost:6060/debug/pprof/goroutine?debug=1
func topStack() string {
	var buf bytes.Buffer
	_ = pprof.Lookup("goroutine").WriteTo(&buf, 1)
	groups := strings.Split(buf.String(), "\n\n")
	lines := strings.Split(groups[0], "\n")
	if len(lines) > 7 {
		lines = lines[:7]
	}
	return strings.Join(lines, "\n")
}

func (r leakReport) result(extra ...lab.Metric) lab.Result {
	summary := "Đúng: số goroutine về lại như ban đầu."
	if r.leaked > 0 {
		summary = fmt.Sprintf("Sai: %d goroutine kẹt lại vĩnh viễn.", r.leaked)
	}
	return lab.Result{
		OK:      r.leaked == 0,
		Summary: summary,
		Metrics: append(extra,
			lab.Metric{Key: "leaked", Label: "Goroutine rò rỉ", Value: float64(r.leaked), Bad: r.leaked > 0},
		),
	}
}

// ---------- bài 1 ----------

// handle gọi dịch vụ trong goroutine và chờ tối đa timeout. Trả true nếu có kết quả kịp.
// release chỉ để thí nghiệm dọn goroutine của bản naive sau khi đo; code thật không có thứ này.
func handle(ctx context.Context, variant string, timeout, service time.Duration, release <-chan struct{}) bool {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	size := 0
	if variant == "buffered" {
		size = 1
	}
	ch := make(chan string, size)

	go func() {
		if variant == "ctx" {
			// Dịch vụ nhận ctx nên dừng ngay khi hết hạn, và lúc gửi cũng có đường thoát.
			select {
			case <-time.After(service):
			case <-ctx.Done():
				return
			}
			select {
			case ch <- "kết quả":
			case <-ctx.Done():
			}
			return
		}
		time.Sleep(service)
		if variant == "buffered" {
			ch <- "kết quả" // luôn có chỗ, gửi xong là thoát
			return
		}
		select {
		case ch <- "kết quả": // không còn ai nhận: kẹt ở đây mãi mãi
		case <-release:
		}
	}()

	select {
	case <-ch:
		return true
	case <-ctx.Done():
		return false
	}
}

func runAbandoned(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	timeout := time.Duration(p["timeout_ms"]) * time.Millisecond
	service := time.Duration(p["service_ms"]) * time.Millisecond
	release := make(chan struct{})
	defer close(release)

	timeouts := 0
	rep := measure(em, service+500*time.Millisecond, func() {
		results := make(chan bool, p["requests"])
		for range p["requests"] {
			go func() { results <- handle(ctx, variant, timeout, service, release) }()
		}
		for range p["requests"] {
			if !<-results {
				timeouts++
			}
		}
		em.Logf("%d request, %d hết timeout", p["requests"], timeouts)
	})
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	return rep.result(
		lab.Metric{Key: "requests", Label: "Request", Value: float64(p["requests"])},
		lab.Metric{Key: "timeouts", Label: "Hết timeout", Value: float64(timeouts)},
		lab.Metric{Key: "stack", Label: "Bộ nhớ stack tăng thêm", Value: rep.stackKB, Unit: "KB", Bad: rep.leaked > 0},
	), nil
}

// ---------- bài 2 ----------

func runForgotten(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	release := make(chan struct{}) // như ở bài 1: chỉ để dọn sau khi đo
	defer close(release)

	done := 0
	rep := measure(em, 500*time.Millisecond, func() {
		for range p["batches"] {
			done += runBatch(ctx, variant, p["workers"], p["items"], release)
		}
		em.Logf("%d batch × %d việc = %d việc đã xong", p["batches"], p["items"], done)
	})
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	return rep.result(lab.Metric{Key: "done", Label: "Việc đã xong", Value: float64(done)}), nil
}

// runBatch bật workers goroutine xử lý items việc, trả số việc đã xong.
func runBatch(ctx context.Context, variant string, workers, items int, release <-chan struct{}) int {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan int)
	results := make(chan int, items)
	for range workers {
		go func() {
			switch variant {
			case "close":
				for j := range jobs { // tự thoát khi jobs bị đóng
					results <- j
				}
			case "ctx":
				for {
					select {
					case j := <-jobs:
						results <- j
					case <-ctx.Done():
						return
					}
				}
			default: // "no-close": giống `for j := range jobs` mà không ai đóng jobs
				for {
					select {
					case j := <-jobs:
						results <- j
					case <-release:
						return
					}
				}
			}
		}()
	}
	for i := range items {
		jobs <- i
	}
	if variant == "close" {
		close(jobs)
	}
	for range items {
		<-results
	}
	return items
}

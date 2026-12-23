// Package workerpool: chủ đề 14. Giới hạn số việc chạy cùng lúc, và làm gì khi việc đến nhanh hơn xử lý.
package workerpool

import (
	"context"
	"embed"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "14", ID: "bounded", Order: 1, Badge: "Cơ bản",
		Title:       "Giới hạn số việc chạy cùng lúc",
		Description: "Có N việc, mỗi việc gọi một dịch vụ chỉ chịu được một số lời gọi đồng thời nhất định.",
		Params: []lab.Param{
			{Key: "tasks", Label: "Số việc", Default: 2000, Min: 10, Max: 20000},
			{Key: "limit", Label: "Số lời gọi đồng thời dịch vụ chịu được", Default: 50, Min: 1, Max: 1000},
			{Key: "work_ms", Label: "Mỗi lời gọi mất (ms)", Default: 5, Min: 1, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "go-per-task", Label: "Mỗi việc một goroutine", Kind: "naive"},
			{ID: "worker-pool", Label: "Worker pool", Kind: "solution"},
			{ID: "semaphore", Label: "Semaphore bằng channel", Kind: "solution"},
			{ID: "errgroup", Label: "errgroup.SetLimit", Kind: "solution"},
		},
		Run: runBounded,
	}, lessonFS, "lesson/bounded"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "14", ID: "overload", Order: 2, Badge: "Khi quá tải",
		Title:       "Việc đến nhanh hơn xử lý",
		Description: "Request đến đều đặn, nhiều hơn sức xử lý của pool. Hàng đợi sẽ ra sao?",
		Params: []lab.Param{
			{Key: "rps", Label: "Request đến mỗi giây", Default: 1000, Min: 10, Max: 5000},
			{Key: "workers", Label: "Số worker", Default: 10, Min: 1, Max: 200},
			{Key: "work_ms", Label: "Mỗi request xử lý (ms)", Default: 20, Min: 1, Max: 200},
			{Key: "duration_ms", Label: "Thời gian nhận tải (ms)", Default: 1500, Min: 200, Max: 10000},
			{Key: "queue", Label: "Sức chứa hàng đợi (bản có giới hạn)", Default: 50, Min: 0, Max: 5000},
			{Key: "deadline_ms", Label: "Client chờ tối đa (ms)", Default: 300, Min: 10, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "unbounded", Label: "Hàng đợi không giới hạn", Kind: "naive"},
			{ID: "reject", Label: "Hàng đợi có giới hạn, đầy thì từ chối", Kind: "solution"},
			{ID: "block", Label: "Đầy thì bắt bên gửi chờ (backpressure)", Kind: "solution"},
		},
		Run: runOverload,
	}, lessonFS, "lesson/overload"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- bài 1: giới hạn đồng thời ----------

// downstream giả lập một dịch vụ, ghi lại số lời gọi đồng thời cao nhất nó phải chịu.
type downstream struct {
	work           time.Duration
	inflight, peak atomic.Int64
	served         atomic.Int64
}

func (d *downstream) call() {
	n := d.inflight.Add(1)
	for {
		p := d.peak.Load()
		if n <= p || d.peak.CompareAndSwap(p, n) {
			break
		}
	}
	time.Sleep(d.work)
	d.inflight.Add(-1)
	d.served.Add(1)
}

func runBounded(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	tasks, limit := p["tasks"], p["limit"]
	svc := &downstream{work: time.Duration(p["work_ms"]) * time.Millisecond}
	em.Logf("%d việc, dịch vụ chịu được %d lời gọi đồng thời, mỗi lời gọi %d ms", tasks, limit, p["work_ms"])

	base := runtime.NumGoroutine()
	peakG := 0
	sample := func() { peakG = max(peakG, runtime.NumGoroutine()-base) }

	start := time.Now()
	if err := runTasks(ctx, variant, tasks, limit, svc.call, sample); err != nil {
		return lab.Result{}, err
	}
	elapsed := time.Since(start)

	peak, served := svc.peak.Load(), svc.served.Load()
	over := peak > int64(limit)
	em.Logf("Xong %d việc sau %.0f ms, cao nhất %d lời gọi cùng lúc", served, ms(elapsed), peak)
	summary := fmt.Sprintf("Đúng: dịch vụ không bao giờ phải chịu quá %d lời gọi cùng lúc.", limit)
	if over {
		summary = fmt.Sprintf("Sai: dịch vụ bị dội %d lời gọi cùng lúc, trong khi chỉ chịu được %d.", peak, limit)
		em.Warn(summary)
	}
	return lab.Result{
		OK:      !over && served == int64(tasks),
		Summary: summary,
		Metrics: []lab.Metric{
			{Key: "served", Label: "Việc đã xong", Value: float64(served)},
			{Key: "peak", Label: "Lời gọi đồng thời cao nhất", Value: float64(peak), Bad: over},
			{Key: "goroutines", Label: "Goroutine tạo thêm (cao nhất)", Value: float64(peakG)},
			{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
		},
	}, nil
}

// runTasks chạy n lần call. sample được gọi ngay sau khi phát hết việc để đo số goroutine.
func runTasks(ctx context.Context, variant string, n, limit int, call, sample func()) error {
	var wg sync.WaitGroup
	defer wg.Wait()

	switch variant {
	case "go-per-task":
		for range n {
			wg.Go(call)
		}
		sample()

	case "worker-pool":
		jobs := make(chan struct{})
		for range limit {
			wg.Go(func() {
				for range jobs {
					call()
				}
			})
		}
		defer close(jobs) // chạy trước wg.Wait() ở trên: worker hết việc thì tự thoát
		for range n {
			select {
			case jobs <- struct{}{}:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		sample()

	case "semaphore":
		sem := make(chan struct{}, limit)
		for range n {
			select {
			case sem <- struct{}{}: // giữ một suất; hết suất thì chờ ở đây
			case <-ctx.Done():
				return ctx.Err()
			}
			wg.Go(func() {
				defer func() { <-sem }()
				call()
			})
		}
		sample()

	case "errgroup":
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(limit)
		for range n {
			g.Go(func() error { // đủ limit thì chính lời gọi g.Go này chờ
				if err := gctx.Err(); err != nil {
					return err
				}
				call()
				return nil
			})
		}
		sample()
		return g.Wait()

	default:
		return fmt.Errorf("variant không biết: %q", variant)
	}
	return nil
}

// ---------- bài 2: quá tải ----------

type overloadStats struct {
	offered, rejected int
	peakQueue         int
	latencies         []time.Duration // từ lúc request tới đến lúc xử lý xong
}

func runOverload(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	capacity := float64(p["workers"]) * 1000 / float64(p["work_ms"])
	em.Logf("Tải đến %d request/s, sức xử lý khoảng %.0f request/s", p["rps"], capacity)

	st, err := overload(ctx, variant, p, em)
	if err != nil {
		return lab.Result{}, err
	}
	deadline := time.Duration(p["deadline_ms"]) * time.Millisecond
	slices.Sort(st.latencies)
	late := 0
	for _, l := range st.latencies {
		if l > deadline {
			late++
		}
	}
	pct := func(q float64) float64 {
		if len(st.latencies) == 0 {
			return 0
		}
		return ms(st.latencies[int(q*float64(len(st.latencies)-1))])
	}
	inTime := len(st.latencies) - late
	em.Logf("Nhận %d, từ chối %d, xong kịp hạn %d, xong trễ %d", len(st.latencies), st.rejected, inTime, late)

	summary := fmt.Sprintf("Đúng: mọi request đã nhận đều xong trong %d ms.", p["deadline_ms"])
	if late > 0 {
		summary = fmt.Sprintf("Sai: %d request đã nhận nhưng xong trễ hơn %d ms, client đã bỏ đi từ trước.", late, p["deadline_ms"])
	}
	return lab.Result{
		OK:      late == 0 && inTime > 0,
		Summary: summary,
		Metrics: []lab.Metric{
			{Key: "offered", Label: "Request bên gửi phát ra", Value: float64(st.offered)},
			{Key: "rejected", Label: "Bị từ chối ngay", Value: float64(st.rejected)},
			{Key: "in_time", Label: "Xong kịp hạn", Value: float64(inTime)},
			{Key: "late", Label: "Xong trễ (công cốc)", Value: float64(late), Bad: late > 0},
			{Key: "p50", Label: "Độ trễ p50", Value: pct(0.5), Unit: "ms"},
			{Key: "p99", Label: "Độ trễ p99", Value: pct(0.99), Unit: "ms", Bad: pct(0.99) > ms(deadline)},
			{Key: "queue", Label: "Hàng đợi dài nhất", Value: float64(st.peakQueue)},
		},
	}, nil
}

func overload(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (overloadStats, error) {
	work := time.Duration(p["work_ms"]) * time.Millisecond
	duration := time.Duration(p["duration_ms"]) * time.Millisecond
	total := p["rps"] * p["duration_ms"] / 1000

	size := p["queue"]
	if variant == "unbounded" {
		size = total + 1 // đủ chỗ cho mọi request: tương đương hàng đợi không giới hạn
	}
	queue := make(chan time.Time, size) // phần tử là thời điểm request tới

	var (
		st overloadStats
		mu sync.Mutex
		wg sync.WaitGroup
	)
	for range p["workers"] {
		wg.Go(func() {
			for arrived := range queue {
				if ctx.Err() != nil {
					continue // bị hủy: bỏ nốt phần còn lại trong hàng
				}
				time.Sleep(work)
				mu.Lock()
				st.latencies = append(st.latencies, time.Since(arrived))
				mu.Unlock()
			}
		})
	}

	start := time.Now()
	nextLog := duration / 4
	for st.offered < total && time.Since(start) < duration && ctx.Err() == nil {
		// Số request đáng lẽ đã tới tính đến lúc này. Tính theo đồng hồ nên không phụ thuộc độ mịn của Sleep.
		due := int(time.Since(start).Seconds() * float64(p["rps"]))
		if variant == "block" {
			due = min(due, st.offered+1) // một bên gửi: gửi xong cái này mới tạo cái tiếp theo
		}
		for ; st.offered < min(due, total); st.offered++ {
			now := time.Now()
			if variant == "reject" {
				select {
				case queue <- now:
				default:
					st.rejected++ // trả 503 ngay, không để client chờ
				}
			} else {
				queue <- now // "block": hàng đầy thì bên gửi đứng ở đây
			}
			st.peakQueue = max(st.peakQueue, len(queue))
		}
		if el := time.Since(start); el >= nextLog {
			em.Logf("sau %4.0f ms: hàng đợi có %d request, đã từ chối %d", ms(el), len(queue), st.rejected)
			nextLog += duration / 4
		}
		if variant != "block" || st.offered >= int(time.Since(start).Seconds()*float64(p["rps"])) {
			time.Sleep(time.Millisecond)
		}
	}
	close(queue)
	wg.Wait()
	return st, ctx.Err()
}

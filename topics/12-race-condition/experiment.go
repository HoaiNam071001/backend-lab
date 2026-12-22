// Package racecondition: chủ đề 12. Nhiều goroutine cùng tăng một bộ đếm dùng chung.
package racecondition

import (
	"context"
	"embed"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "12",
		ID:    "shared-counter",
		Order: 1,
		Badge: "Cơ bản",
		Title: "Bộ đếm dùng chung",
		Description: "N goroutine, mỗi goroutine tăng bộ đếm M lần. Kết quả đúng phải bằng N×M. " +
			"Bản naive đọc rồi ghi không đồng bộ nên mất cập nhật.",
		Params: []lab.Param{
			{Key: "goroutines", Label: "Số goroutine", Default: 100, Min: 2, Max: 2000},
			{Key: "increments", Label: "Số lần tăng mỗi goroutine", Default: 1000, Min: 1, Max: 100000},
			{Key: "widen", Label: "Mở rộng cửa sổ race (1 = có)", Help: "Nhường CPU giữa lúc đọc và lúc ghi để lỗi lộ rõ hơn. Bản đúng vẫn phải đúng.", Default: 1, Min: 0, Max: 1},
		},
		Variants: []lab.Variant{
			{ID: "naive", Label: "Đọc rồi ghi, không khóa", Kind: "naive", Help: "tmp := c; c = tmp+1, không đồng bộ"},
			{ID: "mutex", Label: "sync.Mutex", Kind: "solution"},
			{ID: "atomic", Label: "atomic.AddInt64", Kind: "solution", Help: "Một lệnh nguyên tử, không có khoảng đọc-ghi để mở rộng"},
			{ID: "cas", Label: "CompareAndSwap (lạc quan)", Kind: "solution", Help: "Thử lại khi người khác đã đổi giá trị"},
			{ID: "channel", Label: "Một goroutine sở hữu (channel)", Kind: "solution", Help: "Chỉ một goroutine được đụng vào dữ liệu"},
		},
		Run: run,
	}, lessonFS, "lesson"))
}

func run(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	g, n, widen := p["goroutines"], p["increments"], p["widen"] == 1
	expected := int64(g) * int64(n)
	em.Logf("Bắt đầu %q: %d goroutine × %d lần = %d lần tăng, GOMAXPROCS=%d", variant, g, n, expected, runtime.GOMAXPROCS(0))

	start := time.Now()
	actual, retries, err := count(ctx, variant, g, n, widen)
	if err != nil {
		return lab.Result{}, err
	}
	elapsed := time.Since(start)

	lost := expected - actual
	em.Logf("Xong sau %.1f ms. Kết quả %d, mong đợi %d", float64(elapsed.Microseconds())/1000, actual, expected)
	if lost != 0 {
		em.Warnf("Mất %d lần cập nhật (%.2f%%)", lost, 100*float64(lost)/float64(expected))
	}

	metrics := []lab.Metric{
		{Key: "expected", Label: "Mong đợi", Value: float64(expected)},
		{Key: "actual", Label: "Thực tế", Value: float64(actual), Bad: lost != 0},
		{Key: "lost", Label: "Mất cập nhật", Value: float64(lost), Bad: lost != 0},
		{Key: "ms", Label: "Thời gian", Value: float64(elapsed.Microseconds()) / 1000, Unit: "ms"},
		{Key: "ops", Label: "Thông lượng", Value: float64(expected) / elapsed.Seconds(), Unit: "ops/s"},
	}
	if variant == "cas" {
		metrics = append(metrics, lab.Metric{Key: "retries", Label: "Lần CAS phải thử lại", Value: float64(retries)})
	}
	summary := "Đúng: không mất cập nhật nào."
	if lost != 0 {
		summary = fmt.Sprintf("Sai: mất %d trên %d lần tăng.", lost, expected)
	}
	return lab.Result{OK: lost == 0, Summary: summary, Metrics: metrics}, nil
}

// count chạy g goroutine, mỗi goroutine tăng n lần, trả giá trị cuối và số lần CAS thử lại.
func count(ctx context.Context, variant string, g, n int, widen bool) (final, retries int64, err error) {
	var wg sync.WaitGroup
	yield := func() {
		if widen {
			runtime.Gosched()
		}
	}

	switch variant {
	case "naive":
		// Cố ý sai: đọc, (nhường CPU), ghi, không có đồng bộ nào.
		var c int64
		spawn(&wg, g, func() {
			for i := 0; i < n; i++ {
				tmp := c
				yield()
				c = tmp + 1
			}
		})
		wg.Wait()
		return c, 0, nil

	case "mutex":
		var (
			mu sync.Mutex
			c  int64
		)
		spawn(&wg, g, func() {
			for i := 0; i < n; i++ {
				mu.Lock()
				tmp := c
				yield()
				c = tmp + 1
				mu.Unlock()
			}
		})
		wg.Wait()
		return c, 0, nil

	case "atomic":
		var c atomic.Int64
		spawn(&wg, g, func() {
			for i := 0; i < n; i++ {
				c.Add(1)
			}
		})
		wg.Wait()
		return c.Load(), 0, nil

	case "cas":
		var c, r atomic.Int64
		spawn(&wg, g, func() {
			for i := 0; i < n; i++ {
				for {
					old := c.Load()
					yield()
					if c.CompareAndSwap(old, old+1) {
						break
					}
					r.Add(1)
				}
			}
		})
		wg.Wait()
		return c.Load(), r.Load(), nil

	case "channel":
		inc := make(chan struct{}, 256)
		done := make(chan int64)
		go func() {
			var c int64 // chỉ goroutine này đụng vào c
			for range inc {
				tmp := c
				yield()
				c = tmp + 1
			}
			done <- c
		}()
		spawn(&wg, g, func() {
			for i := 0; i < n; i++ {
				inc <- struct{}{}
			}
		})
		wg.Wait()
		close(inc)
		return <-done, 0, nil
	}
	return 0, 0, fmt.Errorf("variant không biết: %q", variant)
}

func spawn(wg *sync.WaitGroup, g int, fn func()) {
	wg.Add(g)
	for i := 0; i < g; i++ {
		go func() {
			defer wg.Done()
			fn()
		}()
	}
}

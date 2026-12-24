// Package memorymodel: chủ đề 18. Happens-before: vì sao đọc biến dùng chung không đồng bộ là sai.
//
// Các variant "plain" cố ý có data race, nên test của chúng chỉ chạy khi không bật -race.
package memorymodel

import (
	"context"
	"embed"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "18", ID: "reorder", Order: 1, Badge: "Thứ tự bị đảo",
		Title:       "Kết quả tưởng như không thể xảy ra",
		Description: "Hai goroutine: mỗi bên bật cờ của mình rồi nhìn cờ của bên kia. Có khi nào cả hai đều không thấy?",
		Params: []lab.Param{
			{Key: "rounds", Label: "Số lượt thử", Default: 1000000, Min: 1000, Max: 5000000},
		},
		Variants: []lab.Variant{
			{ID: "plain", Label: "Biến thường", Kind: "naive"},
			{ID: "atomic", Label: "sync/atomic", Kind: "solution"},
			{ID: "mutex", Label: "Mutex", Kind: "solution"},
		},
		Run: runReorder,
	}, lessonFS, "lesson/reorder"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "18", ID: "torn", Order: 2, Badge: "Đọc nửa chừng",
		Title:       "Cấu hình nửa cũ nửa mới",
		Description: "Một goroutine cập nhật cấu hình gồm hai trường, các goroutine khác đọc liên tục.",
		Params: []lab.Param{
			{Key: "readers", Label: "Số goroutine đọc", Default: 4, Min: 1, Max: 32},
			{Key: "run_ms", Label: "Chạy trong (ms)", Default: 300, Min: 50, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "plain", Label: "Gán thẳng vào struct chung", Kind: "naive"},
			{ID: "rwmutex", Label: "RWMutex", Kind: "solution"},
			{ID: "pointer", Label: "atomic.Pointer, thay cả bản", Kind: "solution"},
		},
		Run: runTorn,
	}, lessonFS, "lesson/torn"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- bài 1: store buffer ----------

// flags đặt hai cờ cách xa nhau để không nằm chung cache line.
type flags struct {
	x int32
	_ [124]byte
	y int32
	_ [124]byte
}

func runReorder(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	rounds := p["rounds"]
	em.Logf("%d lượt. Mỗi lượt: G1 bật x rồi đọc y, G2 bật y rồi đọc x", rounds)
	start := time.Now()
	both, err := storeBuffer(ctx, variant, rounds)
	if err != nil {
		return lab.Result{}, err
	}
	elapsed := time.Since(start)
	summary := "Đúng: lượt nào cũng có ít nhất một bên thấy cờ của bên kia."
	if both > 0 {
		summary = fmt.Sprintf("Sai: %d lượt cả hai đều đọc thấy 0, dù cả hai đã bật cờ trước khi đọc.", both)
	}
	em.Log(summary)
	return lab.Result{OK: both == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "both", Label: "Lượt cả hai cùng thấy 0", Value: float64(both), Bad: both > 0},
		{Key: "rounds", Label: "Số lượt", Value: float64(rounds)},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

// storeBuffer đếm số lượt mà cả hai goroutine cùng đọc thấy 0.
func storeBuffer(ctx context.Context, variant string, rounds int) (int, error) {
	const batch = 1024 // mỗi đợt chạy trên nhiều cặp cờ, xong cả đợt mới so kết quả
	var (
		fs     = make([]flags, batch)
		r1, r2 = make([]int32, batch), make([]int32, batch)
		mu     sync.Mutex
		both   int
	)
	one := func(mine, other func(i int) *int32, out []int32, gate *atomic.Int32) {
		gate.Add(1)
		for gate.Load() < 2 { // hai bên xuất phát gần như cùng lúc
		}
		switch variant {
		case "plain":
			for i := range batch {
				a, b := mine(i), other(i)
				*a = 1
				out[i] = *b
			}
		case "atomic":
			for i := range batch {
				a, b := mine(i), other(i)
				atomic.StoreInt32(a, 1)
				out[i] = atomic.LoadInt32(b)
			}
		default:
			for i := range batch {
				a, b := mine(i), other(i)
				mu.Lock()
				*a = 1
				mu.Unlock()
				mu.Lock()
				out[i] = *b
				mu.Unlock()
			}
		}
	}
	x := func(i int) *int32 { return &fs[i].x }
	y := func(i int) *int32 { return &fs[i].y }
	for done := 0; done < rounds; done += batch {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		clear(fs)
		var gate atomic.Int32
		var wg sync.WaitGroup
		wg.Go(func() { one(x, y, r1, &gate) })
		wg.Go(func() { one(y, x, r2, &gate) })
		wg.Wait()
		for i := range min(batch, rounds-done) {
			if r1[i] == 0 && r2[i] == 0 {
				both++
			}
		}
	}
	return both, nil
}

// ---------- bài 2: đọc rách ----------

// config: hai trường luôn phải cùng một phiên bản. Mảng đệm mô phỏng cấu hình thật có nhiều trường.
type config struct {
	host int
	_    [6]int
	port int
}

func runTorn(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	var (
		shared config
		mu     sync.RWMutex
		ptr    atomic.Pointer[config]
		stop   atomic.Bool
		torn   atomic.Int64
		reads  atomic.Int64
		writes int
		wg     sync.WaitGroup
	)
	ptr.Store(&config{})
	read := func() config {
		switch variant {
		case "plain":
			return shared
		case "rwmutex":
			mu.RLock()
			defer mu.RUnlock()
			return shared
		default:
			return *ptr.Load()
		}
	}
	write := func(v int) {
		next := config{host: v, port: v}
		switch variant {
		case "plain":
			shared = next
		case "rwmutex":
			mu.Lock()
			shared = next
			mu.Unlock()
		default:
			ptr.Store(&next)
		}
	}
	for range p["readers"] {
		wg.Go(func() {
			var n, bad int64
			for !stop.Load() {
				if c := read(); c.host != c.port {
					bad++
				}
				n++
			}
			reads.Add(n)
			torn.Add(bad)
		})
	}
	deadline := time.Now().Add(time.Duration(p["run_ms"]) * time.Millisecond)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		for range 100 {
			writes++
			write(writes)
		}
	}
	stop.Store(true)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	bad := torn.Load()
	em.Logf("%d lần ghi, %d lần đọc, %d lần đọc thấy host và port khác phiên bản", writes, reads.Load(), bad)
	summary := "Đúng: lần đọc nào cũng thấy một phiên bản trọn vẹn."
	if bad > 0 {
		summary = fmt.Sprintf("Sai: %d lần đọc thấy host của bản này ghép với port của bản khác.", bad)
	}
	return lab.Result{OK: bad == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "torn", Label: "Đọc nửa cũ nửa mới", Value: float64(bad), Bad: bad > 0},
		{Key: "reads", Label: "Triệu lần đọc", Value: float64(reads.Load()) / 1e6},
		{Key: "writes", Label: "Triệu lần ghi", Value: float64(writes) / 1e6},
	}}, nil
}

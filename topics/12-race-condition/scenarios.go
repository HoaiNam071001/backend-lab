package racecondition

// Các thí nghiệm mở rộng: mỗi cái cho thấy một cách sửa ở bài cơ bản thua ở đâu trong tình huống thực tế.

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "12", ID: "two-vars", Order: 2, Badge: "Điểm yếu của atomic",
		Title:       "Chuyển tiền giữa hai tài khoản",
		Description: "Tài khoản A và B mỗi bên 500, tổng luôn phải là 1.000. Nhiều goroutine chuyển tiền qua lại, một goroutine kiểm toán liên tục đọc tổng.",
		Params: []lab.Param{
			{Key: "writers", Label: "Số goroutine chuyển tiền", Default: 8, Min: 1, Max: 64},
			{Key: "transfers", Label: "Số lần chuyển mỗi goroutine", Default: 20000, Min: 100, Max: 200000},
		},
		Variants: []lab.Variant{
			{ID: "two-atomics", Label: "Hai biến atomic riêng", Kind: "naive"},
			{ID: "mutex", Label: "sync.Mutex bao cả hai", Kind: "solution"},
			{ID: "atomic-pointer", Label: "atomic.Pointer tới bản chụp", Kind: "solution"},
		},
		Run: runTwoVars,
	}, lessonFS, "lesson/two-vars"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "12", ID: "lock-io", Order: 3, Badge: "Điểm yếu của mutex",
		Title:       "Giữ khóa trong lúc gọi DB/API",
		Description: "Mỗi request gọi một service chậm rồi cập nhật thống kê dùng chung. Đặt khóa ở đâu quyết định các request chạy song song hay xếp hàng.",
		Params: []lab.Param{
			{Key: "requests", Label: "Số request cùng lúc", Default: 200, Min: 1, Max: 1000},
			{Key: "io_ms", Label: "Thời gian gọi service (ms)", Default: 5, Min: 1, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "lock-all", Label: "Khóa bao cả lời gọi chậm", Kind: "naive"},
			{ID: "lock-narrow", Label: "Gọi xong mới khóa", Kind: "solution"},
		},
		Run: runLockIO,
	}, lessonFS, "lesson/lock-io"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "12", ID: "read-heavy", Order: 4, Badge: "Đọc nhiều, ghi ít",
		Title:       "Cấu hình được đọc liên tục",
		Description: "Nhiều goroutine liên tục đọc một bảng cấu hình, thỉnh thoảng mới có một lần cập nhật. Cả ba cách đều đúng; khác nhau ở tốc độ.",
		Params: []lab.Param{
			{Key: "readers", Label: "Số goroutine đọc", Default: 8, Min: 1, Max: 64},
			{Key: "reads", Label: "Số lần đọc mỗi goroutine", Default: 200000, Min: 1000, Max: 2000000},
			{Key: "keys", Label: "Số khóa đọc trong mỗi lần giữ khóa", Help: "Đoạn đọc càng dài thì RWMutex càng có lợi", Default: 1, Min: 1, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "mutex", Label: "sync.Mutex", Kind: "naive"},
			{ID: "rwmutex", Label: "sync.RWMutex", Kind: "solution"},
			{ID: "atomic-pointer", Label: "atomic.Pointer (copy-on-write)", Kind: "solution"},
		},
		Run: runReadHeavy,
	}, lessonFS, "lesson/read-heavy"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "12", ID: "cas-expensive", Order: 5, Badge: "Điểm yếu của CAS",
		Title:       "CAS khi phép tính tốn kém",
		Description: "Mỗi lần cập nhật phải tính một giá trị mới từ giá trị cũ, phép tính tốn vài chục micro giây. CAS bị chen thì phải tính lại từ đầu.",
		Params: []lab.Param{
			{Key: "goroutines", Label: "Số goroutine", Default: 8, Min: 1, Max: 64},
			{Key: "updates", Label: "Số lần cập nhật mỗi goroutine", Default: 200, Min: 10, Max: 2000},
			{Key: "work_us", Label: "Thời gian tính mỗi lần (µs)", Default: 20, Min: 0, Max: 200},
		},
		Variants: []lab.Variant{
			{ID: "cas", Label: "CompareAndSwap", Kind: "naive"},
			{ID: "mutex", Label: "sync.Mutex", Kind: "solution"},
		},
		Run: runCASExpensive,
	}, lessonFS, "lesson/cas-expensive"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- chuyển tiền ----------

type accounts struct{ a, b int64 }

func runTwoVars(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	writers, n := p["writers"], p["transfers"]
	const start, total = 500, 1000

	var (
		mu     sync.Mutex
		a, b   int64 // cho mutex
		aa, ab atomic.Int64
		snap   atomic.Pointer[accounts]
	)
	aa.Store(start)
	ab.Store(start)
	snap.Store(&accounts{start, start})
	a, b = start, start

	transfer := func(x int64) {
		switch variant {
		case "two-atomics":
			aa.Add(-x) // tiền đã rời A...
			ab.Add(x)  // ...nhưng chưa tới B: người đọc ở giữa thấy thiếu x
		case "mutex":
			mu.Lock()
			a -= x
			b += x
			mu.Unlock()
		case "atomic-pointer":
			for {
				old := snap.Load()
				if snap.CompareAndSwap(old, &accounts{old.a - x, old.b + x}) {
					return
				}
			}
		}
	}
	sum := func() int64 {
		switch variant {
		case "two-atomics":
			return aa.Load() + ab.Load()
		case "mutex":
			mu.Lock()
			defer mu.Unlock()
			return a + b
		default:
			s := snap.Load()
			return s.a + s.b
		}
	}

	em.Logf("%d goroutine × %d lần chuyển, một goroutine kiểm toán đọc tổng liên tục", writers, n)
	var done atomic.Bool
	var checks, bad int64
	var firstBad int64 = -1
	auditDone := make(chan struct{})
	go func() {
		defer close(auditDone)
		for !done.Load() {
			s := sum()
			checks++
			if s != total {
				bad++
				if firstBad < 0 {
					firstBad = s
				}
			}
		}
	}()

	t0 := time.Now()
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < n; i++ {
				x := int64(rand.IntN(10) + 1)
				if rand.IntN(2) == 0 {
					x = -x
				}
				transfer(x)
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(t0)
	done.Store(true)
	<-auditDone
	final := sum()

	if firstBad >= 0 {
		em.Warnf("Kiểm toán thấy tổng = %d ở lần sai đầu tiên (đáng lẽ %d)", firstBad, total)
	}
	em.Logf("Tổng cuối cùng: %d", final)
	ok := bad == 0 && final == total
	summary := fmt.Sprintf("Đúng: %s lần kiểm tra, lần nào tổng cũng là 1.000.", fmtInt(checks))
	if !ok {
		summary = fmt.Sprintf("Sai: %s/%s lần kiểm tra thấy tổng khác 1.000, dù tổng cuối vẫn là %d.", fmtInt(bad), fmtInt(checks), final)
	}
	tx := float64(writers * n)
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "checks", Label: "Lần kiểm tra", Value: float64(checks)},
		{Key: "bad", Label: "Lần thấy tổng sai", Value: float64(bad), Bad: bad > 0},
		{Key: "final", Label: "Tổng cuối", Value: float64(final), Bad: final != total},
		{Key: "tps", Label: "Giao dịch/giây", Value: tx / elapsed.Seconds()},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

func fmtInt(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// ---------- giữ khóa khi gọi I/O ----------

func runLockIO(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n := p["requests"]
	io := time.Duration(p["io_ms"]) * time.Millisecond

	var mu sync.Mutex
	stats := map[int]int{}
	slowCall := func() error { // giả lập gọi DB hoặc API
		select {
		case <-time.After(io):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	em.Logf("%d request cùng lúc, mỗi request gọi service mất %v", n, io)
	lat := make([]time.Duration, n)
	errs := make(chan error, n)
	t0 := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r0 := time.Now()
			var err error
			switch variant {
			case "lock-all":
				mu.Lock()
				err = slowCall() // người khác đứng chờ suốt thời gian này
				stats[i%10]++
				mu.Unlock()
			case "lock-narrow":
				err = slowCall() // gọi song song, không giữ khóa
				mu.Lock()
				stats[i%10]++
				mu.Unlock()
			}
			if err != nil {
				errs <- err
			}
			lat[i] = time.Since(r0)
		}()
	}
	wg.Wait()
	elapsed := time.Since(t0)
	select {
	case err := <-errs:
		return lab.Result{}, err
	default:
	}

	slices.Sort(lat)
	pct := func(q float64) time.Duration { return lat[min(len(lat)-1, int(q*float64(len(lat))))] }
	em.Logf("Request nhanh nhất %.1f ms, chậm nhất %.1f ms", ms(lat[0]), ms(lat[len(lat)-1]))

	parallel := elapsed < 4*io+50*time.Millisecond
	summary := fmt.Sprintf("Các request chạy song song: xong hết sau %.0f ms, gần bằng một lần gọi (%v).", ms(elapsed), io)
	if !parallel {
		summary = fmt.Sprintf("Các request xếp hàng qua một ổ khóa: mất %.0f ms, trong khi mỗi lần gọi chỉ %v. Request cuối chờ %.0f ms.", ms(elapsed), io, ms(lat[len(lat)-1]))
	}
	return lab.Result{OK: parallel, Summary: summary, Metrics: []lab.Metric{
		{Key: "total", Label: "Tổng thời gian", Value: ms(elapsed), Unit: "ms", Bad: !parallel},
		{Key: "p50", Label: "Độ trễ p50", Value: ms(pct(0.50)), Unit: "ms"},
		{Key: "p99", Label: "Độ trễ p99", Value: ms(pct(0.99)), Unit: "ms", Bad: !parallel},
		{Key: "rps", Label: "Request/giây", Value: float64(n) / elapsed.Seconds()},
	}}, nil
}

// ---------- đọc nhiều, ghi ít ----------

func runReadHeavy(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	readers, n, perHold := p["readers"], p["reads"], p["keys"]
	const size = 128
	keys := make([]string, size)
	initial := make(map[string]int, size)
	for i := range keys {
		keys[i] = fmt.Sprintf("feature.%d", i)
		initial[keys[i]] = i
	}

	var (
		mu   sync.Mutex
		rw   sync.RWMutex
		cfg  = initial
		snap atomic.Pointer[map[string]int]
	)
	snap.Store(&initial)

	read := func(i int) int {
		s := 0
		switch variant {
		case "mutex":
			mu.Lock()
			for k := 0; k < perHold; k++ {
				s += cfg[keys[(i+k)%size]]
			}
			mu.Unlock()
		case "rwmutex":
			rw.RLock()
			for k := 0; k < perHold; k++ {
				s += cfg[keys[(i+k)%size]]
			}
			rw.RUnlock()
		case "atomic-pointer":
			m := *snap.Load() // bản chụp không bao giờ bị sửa, đọc thoải mái
			for k := 0; k < perHold; k++ {
				s += m[keys[(i+k)%size]]
			}
		}
		return s
	}
	write := func(v int) {
		switch variant {
		case "mutex":
			mu.Lock()
			cfg[keys[v%size]] = v
			mu.Unlock()
		case "rwmutex":
			rw.Lock()
			cfg[keys[v%size]] = v
			rw.Unlock()
		case "atomic-pointer":
			old := *snap.Load()
			next := make(map[string]int, len(old)) // copy-on-write: chép cả bảng rồi mới sửa
			for k, x := range old {
				next[k] = x
			}
			next[keys[v%size]] = v
			snap.Store(&next) // chỉ một goroutine ghi nên Store là đủ
		}
	}

	em.Logf("%d goroutine × %d lần đọc, mỗi lần đọc %d khóa; một goroutine cập nhật mỗi 1 ms", readers, n, perHold)
	var stop atomic.Bool
	var writes int64
	writerDone := make(chan struct{})
	// Chép map gốc để mỗi lần chạy bắt đầu như nhau (bản mutex/rwmutex sửa trực tiếp lên cfg).
	cfg = make(map[string]int, size)
	for k, v := range initial {
		cfg[k] = v
	}
	go func() {
		defer close(writerDone)
		t := time.NewTicker(time.Millisecond)
		defer t.Stop()
		for !stop.Load() {
			select {
			case <-t.C:
				writes++
				write(int(writes))
			case <-ctx.Done():
				return
			}
		}
	}()

	var sink atomic.Int64
	t0 := time.Now()
	var wg sync.WaitGroup
	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := 0
			for i := 0; i < n; i++ {
				s += read(i)
			}
			sink.Add(int64(s))
		}()
	}
	wg.Wait()
	elapsed := time.Since(t0)
	stop.Store(true)
	<-writerDone
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	total := float64(readers * n)
	nsPer := float64(elapsed.Nanoseconds()) / total * float64(readers) // thời gian mỗi goroutine bỏ ra cho một lần đọc
	em.Logf("Xong sau %.1f ms, %d lần cập nhật", ms(elapsed), writes)
	return lab.Result{OK: true,
		Summary: fmt.Sprintf("Đúng. %s lần đọc mỗi giây.", fmtInt(int64(total/elapsed.Seconds()))),
		Metrics: []lab.Metric{
			{Key: "rps", Label: "Lần đọc/giây", Value: total / elapsed.Seconds()},
			{Key: "ns", Label: "Mỗi lần đọc", Value: nsPer, Unit: "ns"},
			{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
			{Key: "writes", Label: "Lần cập nhật", Value: float64(writes)},
		}}, nil
}

// ---------- CAS khi phép tính tốn kém ----------

// expensive giả lập một phép tính tốn CPU (không ngủ, giữ CPU bận thật).
func expensive(old int64, work time.Duration) int64 {
	t0 := time.Now()
	x := old
	for time.Since(t0) < work {
		x = x*6364136223846793005 + 1442695040888963407
	}
	_ = x
	return old + 1
}

func runCASExpensive(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	g, n := p["goroutines"], p["updates"]
	work := time.Duration(p["work_us"]) * time.Microsecond

	var (
		mu       sync.Mutex
		c        int64
		ac       atomic.Int64
		computes atomic.Int64
	)
	em.Logf("%d goroutine × %d lần cập nhật, mỗi lần tính mất %v", g, n, work)
	t0 := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < g; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < n && ctx.Err() == nil; j++ {
				switch variant {
				case "mutex":
					mu.Lock()
					computes.Add(1)
					c = expensive(c, work) // tính đúng một lần, người khác chờ
					mu.Unlock()
				case "cas":
					for {
						old := ac.Load()
						computes.Add(1)
						next := expensive(old, work) // tính trước, chưa biết có ghi được không
						if ac.CompareAndSwap(old, next) {
							break
						}
						// bị chen: công tính vừa rồi bỏ đi, tính lại
					}
				}
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(t0)
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	final := c + ac.Load()
	want := int64(g * n)
	wasted := computes.Load() - want
	wastePct := 100 * float64(wasted) / float64(computes.Load())
	cpu := time.Duration(computes.Load()) * work

	em.Logf("Tính %d lần cho %d lần cập nhật", computes.Load(), want)
	ok := final == want && wastePct < 10
	summary := fmt.Sprintf("Đúng, và gần như không tính thừa: %d lần tính cho %d lần cập nhật.", computes.Load(), want)
	if final == want && !ok {
		summary = fmt.Sprintf("Kết quả đúng nhưng %.0f%% công tính bị bỏ đi: tính %s lần cho %s lần cập nhật.", wastePct, fmtInt(computes.Load()), fmtInt(want))
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
		{Key: "computes", Label: "Lần tính", Value: float64(computes.Load())},
		{Key: "wasted", Label: "Lần tính thừa", Value: float64(wasted), Bad: !ok},
		{Key: "cpu", Label: "CPU đã đốt (ước tính)", Value: ms(cpu), Unit: "ms", Bad: !ok},
	}}, nil
}

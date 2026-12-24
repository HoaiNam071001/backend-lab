// Package syncprimitives: chủ đề 17. singleflight, errgroup và sync.Pool: mỗi cái giải bài toán nào.
package syncprimitives

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "17", ID: "singleflight", Order: 1, Badge: "singleflight",
		Title:       "100 người cùng hỏi một câu",
		Description: "Nhiều request cùng cần một dữ liệu chưa có trong cache. Hỏi DB bao nhiêu lần là đủ?",
		Params: []lab.Param{
			{Key: "callers", Label: "Số request cùng lúc", Default: 100, Min: 2, Max: 5000},
			{Key: "query_ms", Label: "DB trả lời sau (ms)", Default: 100, Min: 20, Max: 1000},
		},
		Variants: []lab.Variant{
			{ID: "each-calls", Label: "Ai cần thì tự gọi", Kind: "naive"},
			{ID: "leader-ctx", Label: "singleflight, dùng ctx của người đầu", Kind: "naive"},
			{ID: "detached", Label: "singleflight, ctx tách riêng", Kind: "solution"},
		},
		Run: runSingleflight,
	}, lessonFS, "lesson/singleflight"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "17", ID: "errgroup", Order: 2, Badge: "errgroup",
		Title:       "Gọi song song mà một cái lỗi",
		Description: "Trang chi tiết đơn hàng gọi nhiều dịch vụ cùng lúc. Một dịch vụ lỗi rất sớm.",
		Params: []lab.Param{
			{Key: "services", Label: "Số dịch vụ", Default: 5, Min: 2, Max: 50},
			{Key: "service_ms", Label: "Mỗi dịch vụ mất (ms)", Default: 300, Min: 100, Max: 2000},
			{Key: "fail_ms", Label: "Dịch vụ đầu lỗi sau (ms)", Default: 30, Min: 1, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "waitgroup", Label: "WaitGroup, lỗi chỉ ghi log", Kind: "naive"},
			{ID: "errgroup-no-ctx", Label: "errgroup, không truyền ctx", Kind: "naive"},
			{ID: "errgroup-ctx", Label: "errgroup.WithContext", Kind: "solution"},
		},
		Run: runErrgroup,
	}, lessonFS, "lesson/errgroup"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "17", ID: "pool", Order: 3, Badge: "sync.Pool",
		Title:       "Mượn lại buffer thay vì xin mới",
		Description: "Mỗi request cần một buffer lớn để dựng câu trả lời. Dùng lại buffer thì phải cẩn thận điều gì?",
		Params: []lab.Param{
			{Key: "requests", Label: "Số request", Default: 20000, Min: 100, Max: 100000},
			{Key: "buffer_kb", Label: "Cỡ buffer (KB)", Default: 64, Min: 4, Max: 1024},
			{Key: "workers", Label: "Số goroutine", Default: 8, Min: 1, Max: 64},
		},
		Variants: []lab.Variant{
			{ID: "alloc", Label: "Mỗi request xin buffer mới", Kind: "naive"},
			{ID: "pool-no-reset", Label: "sync.Pool, quên Reset", Kind: "naive"},
			{ID: "pool", Label: "sync.Pool, Reset trước khi dùng", Kind: "solution"},
		},
		Run: runPool,
	}, lessonFS, "lesson/pool"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// sleep chờ d, hoặc dừng sớm khi ctx bị hủy, giống một lời gọi I/O biết nghe ctx.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ---------- bài 1: singleflight ----------

func runSingleflight(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	callers, cost := p["callers"], time.Duration(p["query_ms"])*time.Millisecond
	var queries atomic.Int64
	query := func(ctx context.Context) (string, error) { // giả lập DB
		queries.Add(1)
		if err := sleep(ctx, cost); err != nil {
			return "", err
		}
		return "sản phẩm 42", nil
	}
	em.Logf("%d request cùng cần sản phẩm 42. Người đầu tiên đóng trình duyệt sau %.0f ms", callers, ms(cost/2))

	var group singleflight.Group
	get := func(reqCtx context.Context) (string, error) {
		switch variant {
		case "each-calls":
			return query(reqCtx)
		case "leader-ctx":
			v, err, _ := group.Do("product:42", func() (any, error) { return query(reqCtx) })
			if err != nil {
				return "", err
			}
			return v.(string), nil
		default: // detached
			ch := group.DoChan("product:42", func() (any, error) {
				qctx, cancel := context.WithTimeout(context.WithoutCancel(reqCtx), 2*cost+time.Second)
				defer cancel()
				return query(qctx)
			})
			select {
			case r := <-ch:
				if r.Err != nil {
					return "", r.Err
				}
				return r.Val.(string), nil
			case <-reqCtx.Done():
				return "", reqCtx.Err()
			}
		}
	}

	// Người đầu tiên vào trước và bỏ đi giữa chừng.
	leaderCtx, leave := context.WithCancel(ctx)
	defer leave()
	var wg sync.WaitGroup
	wg.Go(func() { _, _ = get(leaderCtx) })
	for queries.Load() == 0 && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	time.AfterFunc(cost/2, leave)

	var failed atomic.Int64
	start := time.Now()
	for range callers - 1 {
		wg.Go(func() {
			if _, err := get(ctx); err != nil {
				failed.Add(1)
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	q, f := queries.Load(), failed.Load()
	em.Logf("DB nhận %d query, %d người ở lại bị lỗi", q, f)
	many := q > int64(max(1, callers/10))
	summary := "Đúng: DB gần như chỉ phải trả lời một lần, ai còn chờ đều có kết quả."
	switch {
	case f > 0:
		summary = fmt.Sprintf("Sai: một người bỏ đi làm %d người khác nhận lỗi.", f)
	case many:
		summary = fmt.Sprintf("Sai: cùng một câu hỏi mà DB phải trả lời %d lần.", q)
	}
	return lab.Result{OK: f == 0 && !many, Summary: summary, Metrics: []lab.Metric{
		{Key: "queries", Label: "Query xuống DB", Value: float64(q), Bad: many},
		{Key: "failed", Label: "Người ở lại bị lỗi oan", Value: float64(f), Bad: f > 0},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

// ---------- bài 2: errgroup ----------

var errPayment = errors.New("dịch vụ thanh toán: 500")

func runErrgroup(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n := p["services"]
	cost, failAt := time.Duration(p["service_ms"])*time.Millisecond, time.Duration(p["fail_ms"])*time.Millisecond
	var finished atomic.Int64 // dịch vụ làm trọn việc dù kết quả sẽ bị bỏ
	call := func(ctx context.Context, i int) error {
		if i == 0 {
			if err := sleep(ctx, failAt); err != nil {
				return err
			}
			return errPayment
		}
		if err := sleep(ctx, cost); err != nil {
			return err
		}
		finished.Add(1)
		return nil
	}

	start := time.Now()
	var got error
	switch variant {
	case "waitgroup":
		var wg sync.WaitGroup
		for i := range n {
			wg.Go(func() {
				if err := call(ctx, i); err != nil {
					em.Warnf("log: %v", err) // ghi log rồi thôi, hàm ngoài không biết
				}
			})
		}
		wg.Wait()
	case "errgroup-no-ctx":
		var g errgroup.Group
		for i := range n {
			g.Go(func() error { return call(ctx, i) })
		}
		got = g.Wait()
	default:
		g, gctx := errgroup.WithContext(ctx)
		for i := range n {
			g.Go(func() error { return call(gctx, i) })
		}
		got = g.Wait()
	}
	elapsed := time.Since(start)
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	lost := !errors.Is(got, errPayment)
	wasted := finished.Load()
	em.Logf("Hàm trả về sau %.0f ms, lỗi nhận được: %v", ms(elapsed), got)
	summary := "Đúng: báo lỗi ngay, các lời gọi còn lại dừng theo."
	switch {
	case lost:
		summary = "Sai: một dịch vụ lỗi nhưng hàm vẫn báo thành công."
	case wasted > 0:
		summary = fmt.Sprintf("Báo lỗi đúng, nhưng phải chờ %d lời gọi vô ích làm xong.", wasted)
	}
	return lab.Result{OK: !lost && wasted == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Lỗi bị nuốt mất", Value: b2f(lost), Bad: lost},
		{Key: "wasted", Label: "Lời gọi làm xong vô ích", Value: float64(wasted), Bad: wasted > 0},
		{Key: "ms", Label: "Client chờ", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ---------- bài 3: sync.Pool ----------

func runPool(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	requests, size := p["requests"], p["buffer_kb"]*1024
	pool := sync.Pool{New: func() any { return bytes.NewBuffer(make([]byte, 0, size)) }}

	// render dựng câu trả lời cho một người dùng. Trả false nếu trong đó có dữ liệu của người khác.
	render := func(user int) bool {
		var buf *bytes.Buffer
		if variant == "alloc" {
			buf = bytes.NewBuffer(make([]byte, 0, size))
		} else {
			buf = pool.Get().(*bytes.Buffer)
			if variant == "pool" {
				buf.Reset()
			} else if buf.Len() > size/2 {
				buf.Truncate(0) // chặn buffer phình vô hạn để thí nghiệm không hết RAM
			}
			defer pool.Put(buf)
		}
		before := buf.Len() // code thật không có dòng này nên không biết buffer đã có gì
		fmt.Fprintf(buf, `{"user":%d}`, user)
		return before == 0
	}

	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	start := time.Now()
	var next, leaked atomic.Int64
	var wg sync.WaitGroup
	for range p["workers"] {
		wg.Go(func() {
			for ctx.Err() == nil {
				i := next.Add(1)
				if i > int64(requests) {
					return
				}
				if !render(int(i)) {
					leaked.Add(1)
				}
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&m1)
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	perReq := float64(m1.TotalAlloc-m0.TotalAlloc) / float64(requests)
	gcs := m1.NumGC - m0.NumGC
	em.Logf("%d request, cấp phát %.0f byte mỗi request, GC chạy %d lần", requests, perReq, gcs)
	wasteful := perReq > float64(size)/2
	bad := leaked.Load()
	summary := "Đúng: gần như không xin thêm bộ nhớ, không lẫn dữ liệu."
	switch {
	case bad > 0:
		summary = fmt.Sprintf("Sai: %d câu trả lời chứa dữ liệu của người dùng khác.", bad)
	case wasteful:
		summary = fmt.Sprintf("Đúng kết quả, nhưng mỗi request xin rồi vứt %.0f KB.", perReq/1024)
	}
	return lab.Result{OK: bad == 0 && !wasteful, Summary: summary, Metrics: []lab.Metric{
		{Key: "leaked", Label: "Trả lời lẫn dữ liệu người khác", Value: float64(bad), Bad: bad > 0},
		{Key: "bytes", Label: "Cấp phát mỗi request", Value: perReq / 1024, Unit: "KB", Bad: wasteful},
		{Key: "gc", Label: "Số lần GC chạy", Value: float64(gcs)},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

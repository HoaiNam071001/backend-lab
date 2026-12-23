// Package contextprop: chủ đề 16. Truyền context qua các tầng để việc thừa dừng lại đúng lúc.
package contextprop

import (
	"context"
	"embed"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "16", ID: "client-disconnect", Order: 1, Badge: "Cơ bản",
		Title:       "Client bỏ đi, server vẫn làm",
		Description: "Client đóng kết nối giữa chừng. Server HTTP thật xem còn chạy bao nhiêu bước thừa.",
		Params: []lab.Param{
			{Key: "requests", Label: "Số request", Default: 50, Min: 1, Max: 500},
			{Key: "steps", Label: "Số bước mỗi request", Default: 5, Min: 2, Max: 20},
			{Key: "step_ms", Label: "Mỗi bước (ms)", Default: 50, Min: 20, Max: 300},
		},
		Variants: []lab.Variant{
			{ID: "background", Label: "Tầng dưới dùng context.Background()", Kind: "naive"},
			{ID: "ignored", Label: "Nhận ctx nhưng không kiểm tra", Kind: "naive"},
			{ID: "propagate", Label: "Truyền ctx xuống tận cùng", Kind: "solution"},
		},
		Run: runDisconnect,
	}, lessonFS, "lesson/client-disconnect"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "16", ID: "timeout-budget", Order: 2, Badge: "Timeout nhiều tầng",
		Title:       "Mỗi tầng một timeout, cộng lại quá hạn",
		Description: "Handler gọi lần lượt 3 dịch vụ, dịch vụ giá đang bị treo. Client chỉ chờ một khoảng nhất định.",
		Params: []lab.Param{
			{Key: "deadline_ms", Label: "Client chờ tối đa (ms)", Default: 300, Min: 200, Max: 3000},
			{Key: "price_ms", Label: "Dịch vụ giá trả lời sau (ms)", Help: "Hai dịch vụ kia luôn mất 40 ms", Default: 1000, Min: 10, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "each-own", Label: "Mỗi lời gọi một timeout riêng", Kind: "naive"},
			{ID: "shared", Label: "Một deadline chung", Kind: "solution"},
			{ID: "budget", Label: "Deadline chung, chia phần từng lời gọi", Kind: "solution"},
		},
		Run: runBudget,
	}, lessonFS, "lesson/timeout-budget"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "16", ID: "after-response", Order: 3, Badge: "Việc sau khi trả lời",
		Title:       "Ghi audit log sau khi đã trả response",
		Description: "Handler trả lời ngay rồi ghi audit log trong goroutine nền. Log có đủ không, có trace ID không?",
		Params: []lab.Param{
			{Key: "requests", Label: "Số request", Default: 50, Min: 1, Max: 500},
			{Key: "write_ms", Label: "Ghi một log mất (ms)", Default: 30, Min: 5, Max: 500},
		},
		Variants: []lab.Variant{
			{ID: "request-ctx", Label: "Dùng luôn r.Context()", Kind: "naive"},
			{ID: "background", Label: "Dùng context.Background()", Kind: "naive"},
			{ID: "without-cancel", Label: "context.WithoutCancel + timeout", Kind: "solution"},
		},
		Run: runAfterResponse,
	}, lessonFS, "lesson/after-response"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// sleepCtx giả lập một lời gọi I/O biết nghe ctx (như pgx, http.NewRequestWithContext).
func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// newServer chạy handler trên một server HTTP thật ở localhost.
func newServer(h http.HandlerFunc) *httptest.Server {
	srv := httptest.NewUnstartedServer(h)
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.Start()
	return srv
}

func get(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

// ---------- bài 1: client ngắt kết nối ----------

func runDisconnect(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	steps, step := p["steps"], time.Duration(p["step_ms"])*time.Millisecond

	var stepsDone, wasted, active atomic.Int64

	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		active.Add(1)
		defer active.Add(-1)
		for range steps {
			// Bước bắt đầu sau khi client đã đi là công việc thừa.
			gone := r.Context().Err() != nil
			var err error
			switch variant {
			case "background":
				err = sleepCtx(context.Background(), step) // cắt đứt dây hủy ở đây
			case "ignored":
				time.Sleep(step) // có r.Context() trong tay nhưng không ai nhìn tới
			default:
				err = sleepCtx(r.Context(), step)
			}
			if err != nil {
				return
			}
			stepsDone.Add(1)
			if gone {
				wasted.Add(1)
			}
		}
	})
	defer srv.Close()

	// Client bỏ đi giữa bước thứ hai.
	leaveAt := step + step/2
	em.Logf("%d request, mỗi request %d bước × %v, client bỏ đi sau %v", p["requests"], steps, step, leaveAt)
	start := time.Now()
	var clients sync.WaitGroup
	for range p["requests"] {
		clients.Go(func() {
			cctx, cancel := context.WithTimeout(ctx, leaveAt)
			defer cancel()
			_ = get(cctx, srv.URL)
		})
	}
	clients.Wait()
	em.Logf("Sau %.0f ms: mọi client đã đóng kết nối", ms(time.Since(start)))
	// Đếm handler đang chạy thay vì chờ đủ số request: máy bận thì có client bỏ đi trước cả khi
	// server kịp nhận, và handler của request đó không bao giờ chạy.
	for active.Load() > 0 && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	busy := time.Since(start)
	em.Logf("Sau %.0f ms: handler cuối cùng mới dừng", ms(busy))

	w := wasted.Load()
	summary := "Đúng: client đi thì server dừng, không bắt đầu thêm bước nào."
	if w > 0 {
		summary = fmt.Sprintf("Sai: server làm thêm %d bước cho những client đã bỏ đi.", w)
	}
	return lab.Result{OK: w == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "steps", Label: "Bước đã làm", Value: float64(stepsDone.Load())},
		{Key: "wasted", Label: "Bước thừa", Value: float64(w), Bad: w > 0},
		{Key: "after", Label: "Server còn bận sau khi client đi", Value: max(0, ms(busy-leaveAt)), Unit: "ms", Bad: w > 0},
	}}, nil
}

// ---------- bài 2: ngân sách thời gian ----------

func runBudget(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	deadline := time.Duration(p["deadline_ms"]) * time.Millisecond
	const fast = 40 * time.Millisecond
	services := []struct {
		name string
		took time.Duration
	}{
		{"user", fast},
		{"giá", time.Duration(p["price_ms"]) * time.Millisecond},
		{"tồn kho", fast},
	}

	start := time.Now()
	root := ctx
	if variant != "each-own" {
		var cancel context.CancelFunc
		root, cancel = context.WithTimeout(ctx, deadline)
		defer cancel()
	}

	okCalls := 0
	for i, svc := range services {
		cctx, cancel := root, context.CancelFunc(func() {})
		switch variant {
		case "each-own":
			cctx, cancel = context.WithTimeout(root, deadline) // mỗi lời gọi lại được đủ deadline
		case "budget":
			// Chia phần thời gian còn lại cho số lời gọi còn lại.
			end, _ := root.Deadline()
			cctx, cancel = context.WithTimeout(root, time.Until(end)/time.Duration(len(services)-i))
		}
		t0 := time.Now()
		err := sleepCtx(cctx, svc.took)
		cancel()
		if err == nil {
			okCalls++
			em.Logf("gọi %s: xong sau %.0f ms", svc.name, ms(time.Since(t0)))
			continue
		}
		// Lỗi thì dùng dữ liệu dự phòng cho phần này rồi đi tiếp.
		em.Warnf("gọi %s: %v sau %.0f ms, dùng dữ liệu dự phòng", svc.name, err, ms(time.Since(t0)))
	}
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	total := time.Since(start)
	const slack = 30 * time.Millisecond // sai số lập lịch
	late := total > deadline+slack
	summary := fmt.Sprintf("Đúng: trả lời sau %.0f ms, trong hạn %d ms.", ms(total), p["deadline_ms"])
	if late {
		summary = fmt.Sprintf("Sai: trả lời sau %.0f ms, client chỉ chờ %d ms nên đã bỏ đi.", ms(total), p["deadline_ms"])
	}
	return lab.Result{OK: !late, Summary: summary, Metrics: []lab.Metric{
		{Key: "total", Label: "Tổng thời gian trả lời", Value: ms(total), Unit: "ms", Bad: late},
		{Key: "ok_calls", Label: "Lời gọi có dữ liệu thật", Value: float64(okCalls), Unit: fmt.Sprintf("/ %d", len(services))},
	}}, nil
}

// ---------- bài 3: việc nền sau khi trả response ----------

type traceKey struct{}

func runAfterResponse(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	write := time.Duration(p["write_ms"]) * time.Millisecond
	var written, traced, lost atomic.Int64
	var jobs sync.WaitGroup

	audit := func(ctx context.Context) {
		if err := sleepCtx(ctx, write); err != nil {
			if lost.Add(1) == 1 {
				em.Warnf("ghi audit log lỗi: %v", err)
			}
			return
		}
		written.Add(1)
		if ctx.Value(traceKey{}) != nil {
			traced.Add(1)
		}
	}

	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		rctx := context.WithValue(r.Context(), traceKey{}, "trace-123") // như middleware tracing
		jobs.Go(func() {
			switch variant {
			case "request-ctx":
				audit(rctx)
			case "background":
				audit(context.Background())
			default:
				// Giữ giá trị (trace ID), bỏ tín hiệu hủy, và đặt hạn riêng để không chạy mãi.
				actx, cancel := context.WithTimeout(context.WithoutCancel(rctx), 5*time.Second)
				defer cancel()
				audit(actx)
			}
		})
		fmt.Fprintln(w, "ok") // handler trả về ngay sau dòng này, lúc đó r.Context() bị hủy
	})
	defer srv.Close()

	n := p["requests"]
	for range n {
		if err := get(ctx, srv.URL); err != nil {
			return lab.Result{}, err
		}
	}
	jobs.Wait()
	em.Logf("%d response 200, %d log ghi được, %d log có trace ID", n, written.Load(), traced.Load())

	ok := written.Load() == int64(n) && traced.Load() == int64(n)
	summary := "Đúng: đủ audit log và log nào cũng có trace ID."
	switch {
	case lost.Load() > 0:
		summary = fmt.Sprintf("Sai: mất %d/%d audit log dù client đều nhận 200.", lost.Load(), n)
	case !ok:
		summary = fmt.Sprintf("Sai: %d log không có trace ID, không lần ra request nào đã gây ra.", int64(n)-traced.Load())
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "requests", Label: "Response 200", Value: float64(n)},
		{Key: "written", Label: "Audit log ghi được", Value: float64(written.Load()), Bad: written.Load() < int64(n)},
		{Key: "traced", Label: "Log có trace ID", Value: float64(traced.Load()), Bad: traced.Load() < int64(n)},
	}}, nil
}

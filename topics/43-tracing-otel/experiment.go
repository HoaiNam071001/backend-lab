// Package tracing: chủ đề 43. Một request đi qua nhiều dịch vụ: tìm chỗ chậm, và giữ lại đúng những trace đáng xem.
package tracing

import (
	"context"
	"embed"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "43", ID: "propagate", Order: 1, Badge: "Nối các mảnh",
		Title:       "Trang thanh toán chậm, lỗi của dịch vụ nào?",
		Description: "Bốn dịch vụ HTTP chạy thật trên máy bạn, gọi nhau qua mạng. Một trong số đó chậm.",
		Params:      []lab.Param{{Key: "slow_ms", Label: "Dịch vụ chậm mất (ms)", Default: 200, Min: 100, Max: 1000}},
		Variants: []lab.Variant{
			{ID: "separate", Label: "Mỗi dịch vụ tự ghi nhận riêng", Kind: "naive"},
			{ID: "linked", Label: "Chuyển mã trace qua header", Kind: "solution"},
		},
		Run: runPropagate,
	}, lessonFS, "lesson/propagate"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "43", ID: "sampling", Order: 2, Badge: "Giữ lại cái nào",
		Title:       "Giữ 1% trace, và không có cái nào bị lỗi",
		Description: "Lưu mọi trace thì quá tốn. Bỏ bớt thế nào để khi có sự cố vẫn còn cái mà xem? (Mô phỏng)",
		Params: []lab.Param{
			{Key: "requests", Label: "Số request", Default: 200000, Min: 50000, Max: 2000000},
			{Key: "errors", Label: "Số request lỗi", Default: 100, Min: 20, Max: 200},
		},
		Variants: []lab.Variant{
			{ID: "head", Label: "Tung xúc xắc lúc request vừa tới", Kind: "naive"},
			{ID: "tail", Label: "Chờ xong rồi mới quyết định", Kind: "solution"},
		},
		Run: runSampling,
	}, lessonFS, "lesson/sampling"))
}

// ---------- bài 1 ----------

// service là một dịch vụ HTTP: làm việc của mình, rồi gọi lần lượt các dịch vụ phía sau.
type service struct {
	name  string
	work  time.Duration
	calls []*service
	url   string
}

func (s *service) start(c *collector, linked bool) (stop func()) {
	var stops []func()
	for _, x := range s.calls {
		stops = append(stops, x.start(c, linked))
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sp := c.begin(s.name, r.Header.Get("traceparent"))
		defer c.finish(sp)
		time.Sleep(s.work)
		for _, x := range s.calls {
			header := ""
			if linked {
				header = sp.traceparent() // một dòng này là tất cả khác biệt
			}
			if err := get(r.Context(), x.url, header); err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
		}
	}))
	s.url = srv.URL
	return func() {
		srv.Close() // chờ handler chạy xong, nên span nào cũng đã được ghi
		for _, f := range stops {
			f()
		}
	}
}

func get(ctx context.Context, url, traceparent string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if traceparent != "" {
		req.Header.Set("traceparent", traceparent)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s trả về %d", url, resp.StatusCode)
	}
	return nil
}

const guilty = "chống gian lận"

func runPropagate(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const quick = 20 * time.Millisecond
	fraud := &service{name: guilty, work: time.Duration(p["slow_ms"]) * time.Millisecond}
	bank := &service{name: "ngân hàng", work: quick}
	payment := &service{name: "thanh toán", work: quick, calls: []*service{fraud, bank}}
	order := &service{name: "đơn hàng", work: quick, calls: []*service{payment}}
	c := &collector{}
	stop := order.start(c, variant == "linked")
	err := get(ctx, order.url, "")
	stop()
	if err != nil {
		return lab.Result{}, err
	}
	traces, spans := c.traces(), 0
	culprit := ""
	for id, t := range traces {
		spans += len(t)
		em.Logf("trace %s…", id[:8])
		for _, line := range waterfall(t) {
			em.Log(line)
		}
		if len(traces) > 1 {
			continue
		}
		worst := time.Duration(-1)
		for _, s := range t {
			if own := selfTime(s, t); own > worst {
				worst, culprit = own, s.name
			}
		}
		em.Logf("Tốn thời gian của riêng mình nhiều nhất: %s, %d ms", culprit, worst.Milliseconds())
	}
	good := len(traces) == 1 && culprit == guilty
	summary := fmt.Sprintf("Đúng: một trace duy nhất, chỉ thẳng vào \"%s\".", culprit)
	if !good {
		summary = fmt.Sprintf("Sai: một request thành %d trace rời nhau, không biết cái nào đi với cái nào.", len(traces))
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "traces", Label: "Số trace cho 1 request", Value: float64(len(traces)), Bad: len(traces) != 1},
		{Key: "spans", Label: "Số span", Value: float64(spans)},
	}}, nil
}

// ---------- bài 2 ----------

func runSampling(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const spansPerTrace = 8
	rng := rand.New(rand.NewPCG(1, 2))
	n, every := p["requests"], p["requests"]/p["errors"]
	kept, keptErr, errs, buffered := 0, 0, 0, 0
	for i := 1; i <= n; i++ {
		keep := rng.IntN(100) == 0 // 1%
		failed := i%every == 0
		if failed {
			errs++
		}
		if variant == "tail" {
			buffered += spansPerTrace // phải giữ tạm mọi span tới khi trace kết thúc
			keep = keep || failed
		}
		if keep {
			kept++
			if failed {
				keptErr++
			}
		}
	}
	pct := 100 * float64(kept) / float64(n)
	em.Logf("%d request, %d lỗi. Lưu %d trace (%.2f%%), trong đó %d trace lỗi", n, errs, kept, pct, keptErr)
	good := keptErr == errs
	summary := fmt.Sprintf("Đúng: lưu %.2f%% trace mà có đủ cả %d trace lỗi.", pct, errs)
	if !good {
		summary = fmt.Sprintf("Sai: %d request lỗi, chỉ còn trace của %d cái để xem.", errs, keptErr)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "errors", Label: "Trace lỗi còn giữ", Value: float64(keptErr), Unit: fmt.Sprintf("/ %d", errs), Bad: !good},
		{Key: "stored", Label: "Trace phải lưu", Value: pct, Unit: "%"},
		{Key: "buffered", Label: "Span phải đi qua chỗ giữ tạm", Value: float64(buffered)},
	}}, nil
}

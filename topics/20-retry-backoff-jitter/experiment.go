// Package retry: chủ đề 20. Retry sai cách làm sự cố nặng thêm; backoff, jitter và retry budget chặn điều đó.
package retry

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "20", ID: "storm", Order: 1, Badge: "Bão retry",
		Title:       "Server vừa sống lại, mọi client cùng ập vào",
		Description: "Server khởi động lại xong, mọi client cùng kết nối lại một lúc. Cách retry quyết định server có gượng dậy được không.",
		Params: []lab.Param{
			{Key: "clients", Label: "Số client", Default: 500, Min: 10, Max: 3000},
			{Key: "capacity", Label: "Server phục vụ được mỗi giây", Default: 1000, Min: 100, Max: 10000},
			{Key: "base_ms", Label: "Lần chờ đầu tiên (ms)", Default: 50, Min: 5, Max: 500},
			{Key: "deadline_ms", Label: "Client bỏ cuộc sau (ms)", Default: 3000, Min: 1000, Max: 10000},
		},
		Variants: []lab.Variant{
			{ID: "immediate", Label: "Lỗi thì gọi lại ngay", Kind: "naive"},
			{ID: "backoff", Label: "Exponential backoff, không jitter", Kind: "naive"},
			{ID: "jitter", Label: "Exponential backoff + full jitter", Kind: "solution"},
		},
		Run: runStorm,
	}, lessonFS, "lesson/storm"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "20", ID: "amplify", Order: 2, Badge: "Retry nhân lên",
		Title:       "Ba tầng cùng retry ba lần",
		Description: "App gọi Gateway, Gateway gọi Order, Order gọi DB. DB hỏng. DB nhận bao nhiêu lời gọi cho mỗi lần người dùng bấm?",
		Params: []lab.Param{
			{Key: "requests", Label: "Số lần người dùng bấm", Default: 1000, Min: 1, Max: 20000},
			{Key: "attempts", Label: "Mỗi tầng gọi tối đa", Default: 3, Min: 1, Max: 5},
			{Key: "fail_pct", Label: "DB lỗi (%)", Help: "100 = hỏng hẳn, 5 = chập chờn", Default: 100, Min: 0, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "every-layer", Label: "Tầng nào cũng retry", Kind: "naive"},
			{ID: "one-layer", Label: "Chỉ tầng sát DB retry", Kind: "solution"},
			{ID: "budget", Label: "Một tầng + retry budget 10%", Kind: "solution"},
		},
		Run: runAmplify,
	}, lessonFS, "lesson/amplify"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- bài 1 ----------

var errBusy = errors.New("503 quá tải")

// server có sức xử lý cố định. Từ chối một request cũng tốn công (nhận kết nối, đọc, trả lỗi):
// ở đây tính bằng 1/10 công phục vụ một request.
type server struct {
	mu       sync.Mutex
	rate     float64 // đơn vị công làm được mỗi giây
	burst    float64 // phần công được phép dồn trước khi từ chối
	backlog  float64 // công đang dồn
	last     time.Time
	start    time.Time
	total    int
	perSlice map[int]int // số request theo từng khoảng 10 ms
}

func newServer(rate float64) *server {
	now := time.Now()
	return &server{rate: rate, burst: rate / 50, last: now, start: now, perSlice: map[int]int{}}
}

func (s *server) handle() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.backlog = max(0, s.backlog-now.Sub(s.last).Seconds()*s.rate)
	s.last = now
	s.total++
	s.perSlice[int(now.Sub(s.start)/(10*time.Millisecond))]++
	if s.backlog+1 > s.burst {
		s.backlog += 0.1
		return errBusy
	}
	s.backlog++
	return nil
}

// wait trả thời gian chờ trước lần thử tiếp theo.
func wait(variant string, attempt int, base time.Duration) time.Duration {
	const ceiling = time.Second
	if variant == "immediate" {
		return time.Millisecond // chỉ là thời gian đi về trên mạng
	}
	d := min(ceiling, base<<min(attempt, 10))
	if variant == "jitter" {
		return rand.N(d) + 1 // full jitter: ngẫu nhiên trong [0, d)
	}
	return d
}

func runStorm(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	clients := p["clients"]
	base, deadline := time.Duration(p["base_ms"])*time.Millisecond, time.Duration(p["deadline_ms"])*time.Millisecond
	em.Logf("%d client cùng kết nối lại, server phục vụ được %d/giây: nhanh nhất cũng cần %.0f ms",
		clients, p["capacity"], float64(clients)*1000/float64(p["capacity"]))

	srv := newServer(float64(p["capacity"]))
	var served, gaveUp atomic.Int64
	var lastOK atomic.Int64
	var wg sync.WaitGroup
	for range clients {
		wg.Go(func() {
			for attempt := 0; ctx.Err() == nil; attempt++ {
				if srv.handle() == nil {
					served.Add(1)
					at := int64(time.Since(srv.start))
					for old := lastOK.Load(); at > old && !lastOK.CompareAndSwap(old, at); old = lastOK.Load() {
					}
					return
				}
				d := wait(variant, attempt, base)
				if time.Since(srv.start)+d > deadline {
					gaveUp.Add(1)
					return
				}
				time.Sleep(d)
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	peak, slices := 0, 0
	for i, n := range srv.perSlice {
		slices = max(slices, i+1)
		if i > 0 { // bỏ đợt đầu: cách nào cũng dồn như nhau
			peak = max(peak, n)
		}
	}
	for i, shown := 0, 0; i < slices && shown < 12; i++ {
		if n := srv.perSlice[i]; n >= max(20, peak/2) {
			em.Logf("t = %4d ms: %d request trong 10 ms", i*10, n)
			shown++
		}
	}
	fail := gaveUp.Load()
	em.Logf("Phục vụ được %d, bỏ cuộc %d, server nhận tổng cộng %d request", served.Load(), fail, srv.total)
	summary := fmt.Sprintf("Đúng: mọi client đều được phục vụ, người cuối cùng sau %.0f ms.", ms(time.Duration(lastOK.Load())))
	if fail > 0 {
		summary = fmt.Sprintf("Sai: %d/%d client bỏ cuộc dù server còn sống suốt từ đầu.", fail, clients)
	}
	return lab.Result{OK: fail == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "failed", Label: "Client bỏ cuộc", Value: float64(fail), Bad: fail > 0},
		{Key: "total", Label: "Request server phải nhận", Value: float64(srv.total)},
		{Key: "per_client", Label: "Request mỗi client", Value: float64(srv.total) / float64(clients)},
		{Key: "peak", Label: "Đợt retry đông nhất (10 ms)", Value: float64(peak)},
		{Key: "last", Label: "Người cuối được phục vụ sau", Value: ms(time.Duration(lastOK.Load())), Unit: "ms"},
	}}, nil
}

// ---------- bài 2 ----------

var errDB = errors.New("DB lỗi")

// budget cho phép retry tối đa 10% số request, cộng một ít vốn ban đầu cho lúc ít tải.
type budget struct{ tokens float64 }

func (b *budget) onRequest() { b.tokens = min(b.tokens+0.1, 10) }
func (b *budget) allow() bool {
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// withRetry gọi fn tối đa attempts lần. allow (có thể nil) quyết định có được thử lại không.
func withRetry(attempts int, allow func() bool, fn func() error) error {
	err := fn()
	for i := 1; i < attempts && err != nil; i++ {
		if allow != nil && !allow() {
			break
		}
		err = fn() // code thật phải chờ backoff + jitter ở đây
	}
	return err
}

func runAmplify(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n, attempts := p["requests"], p["attempts"]
	rng := rand.New(rand.NewPCG(1, 2)) // hạt cố định để ba cách gặp cùng kiểu lỗi
	calls := 0
	db := func() error {
		calls++
		if rng.IntN(100) < p["fail_pct"] {
			return errDB
		}
		return nil
	}

	outer := 1 // số lần thử ở hai tầng ngoài
	var allow func() bool
	b := &budget{tokens: 10}
	switch variant {
	case "every-layer":
		outer = attempts
	case "budget":
		allow = b.allow
	}
	order := func() error { return withRetry(attempts, allow, db) }
	gateway := func() error { return withRetry(outer, nil, order) }
	app := func() error { return withRetry(outer, nil, gateway) }

	userErrors := 0
	for i := range n {
		if err := ctx.Err(); err != nil {
			return lab.Result{}, err
		}
		b.onRequest()
		before := calls
		if app() != nil {
			userErrors++
		}
		if i == 0 {
			em.Logf("Lần bấm đầu tiên: DB nhận %d lời gọi", calls-before)
		}
	}
	perReq := float64(calls) / float64(n)
	bad := perReq > float64(attempts)
	em.Logf("%d lần bấm thành %d lời gọi xuống DB, người dùng thấy lỗi %d lần", n, calls, userErrors)
	summary := fmt.Sprintf("Đúng: mỗi lần bấm chỉ thành %.1f lời gọi xuống DB.", perReq)
	if bad {
		summary = fmt.Sprintf("Sai: mỗi lần bấm thành %.0f lời gọi, dội vào một DB đang hỏng.", perReq)
	}
	return lab.Result{OK: !bad, Summary: summary, Metrics: []lab.Metric{
		{Key: "per_request", Label: "Lời gọi DB cho mỗi lần bấm", Value: perReq, Bad: bad},
		{Key: "calls", Label: "Tổng lời gọi xuống DB", Value: float64(calls)},
		{Key: "errors", Label: "Người dùng thấy lỗi", Value: float64(userErrors)},
	}}, nil
}

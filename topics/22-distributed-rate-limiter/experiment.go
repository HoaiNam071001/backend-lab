// Package ratelimiter: chủ đề 22. Nhiều server cùng đếm một giới hạn: đếm ở đâu, đếm sao cho không sót.
package ratelimiter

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
		Topic: "22", ID: "count", Order: 1, Badge: "Đếm chung",
		Title:       "Giới hạn 100 mà lọt mấy trăm",
		Description: "Nhiều server cùng phục vụ một khách, khách chỉ được 100 request mỗi phút. (Redis thu nhỏ viết bằng Go)",
		Params: []lab.Param{
			{Key: "limit", Label: "Giới hạn mỗi phút", Default: 100, Min: 20, Max: 300},
			{Key: "servers", Label: "Số server", Default: 8, Min: 2, Max: 20},
			{Key: "requests", Label: "Số request khách gửi", Default: 1000, Min: 800, Max: 3000},
		},
		Variants: []lab.Variant{
			{ID: "in-memory", Label: "Mỗi server tự đếm trong RAM", Kind: "naive"},
			{ID: "get-set", Label: "Đếm trên Redis: GET rồi SET", Kind: "naive"},
			{ID: "atomic", Label: "Đếm trên Redis bằng một lệnh nguyên tử", Kind: "solution"},
		},
		Run: runCount,
	}, lessonFS, "lesson/count"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "22", ID: "window", Order: 2, Badge: "Chọn thuật toán",
		Title:       "Hai lần giới hạn trong 0,2 giây",
		Description: "Đếm theo từng giây tròn thì khách canh đúng lúc đồng hồ nhảy. (Mô phỏng thời gian ảo)",
		Params: []lab.Param{
			{Key: "limit", Label: "Giới hạn mỗi giây", Default: 100, Min: 20, Max: 1000},
		},
		Variants: []lab.Variant{
			{ID: "fixed", Label: "Đếm theo giây tròn", Kind: "naive"},
			{ID: "sliding-log", Label: "Nhớ giờ của từng request", Kind: "solution"},
			{ID: "token-bucket", Label: "Xô token", Kind: "solution"},
		},
		Run: runWindow,
	}, lessonFS, "lesson/window"))
}

// ---------- bài 1 ----------

// redis là bản thu nhỏ: làm từng lệnh một, và mỗi lệnh mất một vòng mạng.
type redis struct {
	mu   sync.Mutex
	data map[string]int
}

const roundTrip = time.Millisecond

func (r *redis) do(fn func(data map[string]int)) {
	time.Sleep(roundTrip / 2)
	r.mu.Lock()
	fn(r.data)
	r.mu.Unlock()
	time.Sleep(roundTrip / 2)
}

func (r *redis) get(key string) (v int) { r.do(func(d map[string]int) { v = d[key] }); return v }
func (r *redis) set(key string, v int)  { r.do(func(d map[string]int) { d[key] = v }) }

// incr vừa cộng vừa trả số mới trong một lệnh, không ai chen vào giữa được.
func (r *redis) incr(key string) (v int) {
	r.do(func(d map[string]int) { d[key]++; v = d[key] })
	return v
}

func runCount(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const key = "khach-7:12h05"
	limit, servers := p["limit"], p["servers"]
	shared := &redis{data: map[string]int{}}
	local := make([]atomic.Int64, servers)
	allow := func(server int) bool {
		switch variant {
		case "in-memory":
			return local[server].Add(1) <= int64(limit)
		case "get-set":
			n := shared.get(key)
			if n >= limit {
				return false
			}
			shared.set(key, n+1)
			return true
		default:
			return shared.incr(key) <= limit
		}
	}
	var next, allowed atomic.Int64
	var wg sync.WaitGroup
	for range servers * 5 { // mỗi server có 5 request chạy cùng lúc
		wg.Go(func() {
			for ctx.Err() == nil {
				i := next.Add(1)
				if i > int64(p["requests"]) {
					return
				}
				if allow(int(i) % servers) {
					allowed.Add(1)
				}
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	got := int(allowed.Load())
	em.Logf("%d request, giới hạn %d, cho qua %d", p["requests"], limit, got)
	good := got == limit
	summary := fmt.Sprintf("Đúng: cho qua đúng %d request.", got)
	if !good {
		summary = fmt.Sprintf("Sai: giới hạn %d mà cho qua %d, gấp %.1f lần.", limit, got, float64(got)/float64(limit))
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "allowed", Label: "Request được cho qua", Value: float64(got), Unit: fmt.Sprintf("/ %d", limit), Bad: !good},
		{Key: "times", Label: "So với giới hạn", Value: float64(got) / float64(limit), Unit: "lần", Bad: !good},
	}}, nil
}

// ---------- bài 2 ----------

// limiter quyết định một request lúc now (mili giây) có được qua không. state là số lượng con số phải nhớ.
type limiter interface {
	allow(now float64) bool
	state() int
}

type fixedWindow struct{ limit, second, n int }

func (f *fixedWindow) allow(now float64) bool {
	if s := int(now / 1000); s != f.second {
		f.second, f.n = s, 0
	}
	f.n++
	return f.n <= f.limit
}
func (f *fixedWindow) state() int { return 2 }

type slidingLog struct {
	limit int
	times []float64
	peak  int
}

func (s *slidingLog) allow(now float64) bool {
	for len(s.times) > 0 && s.times[0] <= now-1000 {
		s.times = s.times[1:]
	}
	if len(s.times) >= s.limit {
		return false
	}
	s.times = append(s.times, now)
	s.peak = max(s.peak, len(s.times))
	return true
}
func (s *slidingLog) state() int { return s.peak }

// tokenBucket: xô chứa tối đa size token, mỗi giây rót thêm rate token. Mỗi request lấy một.
type tokenBucket struct{ rate, size, tokens, last float64 }

func (b *tokenBucket) allow(now float64) bool {
	b.tokens = min(b.size, b.tokens+(now-b.last)/1000*b.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
func (b *tokenBucket) state() int { return 2 }

func runWindow(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	limit := p["limit"]
	var l limiter
	switch variant {
	case "fixed":
		l = &fixedWindow{limit: limit, second: -1}
	case "sliding-log":
		l = &slidingLog{limit: limit}
	default:
		size := float64(limit) / 5
		l = &tokenBucket{rate: float64(limit), size: size, tokens: size}
	}
	// Khách im lặng, rồi dồn hết vào 0,1 giây trước và 0,1 giây sau mỗi lần đồng hồ nhảy.
	var passed []float64
	for round := range 5 {
		edge := float64(round*2+1) * 1000
		for i := range 4 * limit {
			if t := edge - 100 + 200*float64(i)/float64(4*limit); l.allow(t) {
				passed = append(passed, t)
			}
		}
	}
	worst, from := 0, 0
	for i, t := range passed {
		for passed[from] <= t-1000 {
			from++
		}
		worst = max(worst, i-from+1)
	}
	good := float64(worst) <= 1.2*float64(limit)
	em.Logf("Cho qua tổng cộng %d request. Một giây đông nhất: %d request", len(passed), worst)
	summary := fmt.Sprintf("Đúng: giây đông nhất chỉ có %d request.", worst)
	if !good {
		summary = fmt.Sprintf("Sai: có một giây lọt %d request, gấp %.1f lần giới hạn.", worst, float64(worst)/float64(limit))
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "worst", Label: "Giây đông nhất", Value: float64(worst), Unit: "request", Bad: !good},
		{Key: "state", Label: "Số phải nhớ cho mỗi khách", Value: float64(l.state())},
	}}, nil
}

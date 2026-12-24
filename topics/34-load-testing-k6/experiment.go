// Package loadtest: chủ đề 34. Load test hay nói dối: đo sai cách thì sự cố không hiện ra, đọc sai số thì chọn sai công suất.
package loadtest

import (
	"context"
	"embed"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "34", ID: "omission", Order: 1, Badge: "Coordinated omission",
		Title:       "Server đứng hình 2 giây, báo cáo ghi p99 = 1 ms",
		Description: "Cùng một server, cùng một lần đứng hình, hai công cụ đo ra hai con số khác nhau hàng nghìn lần. (Mô phỏng 20 giây)",
		Params: []lab.Param{
			{Key: "freeze_ms", Label: "Server đứng hình (ms)", Default: 2000, Min: 500, Max: 5000},
			{Key: "rps", Label: "Request mỗi giây", Default: 100, Min: 50, Max: 500},
		},
		Variants: []lab.Variant{
			{ID: "closed", Label: "Chờ trả lời xong mới gửi cái tiếp theo", Kind: "naive"},
			{ID: "open", Label: "Gửi đúng lịch, tính từ lúc đáng lẽ phải gửi", Kind: "solution"},
		},
		Run: runOmission,
	}, lessonFS, "lesson/omission"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "34", ID: "capacity", Order: 2, Badge: "Tìm giới hạn",
		Title:       "Hệ thống chịu được bao nhiêu request mỗi giây?",
		Description: "Cam kết: 99% request dưới 200 ms. Ba cách test cho ba câu trả lời, rồi chạy thật 10 phút để kiểm chứng. (Mô phỏng)",
		Params: []lab.Param{
			{Key: "workers", Label: "Số worker của server", Help: "Mỗi request mất trung bình 20 ms", Default: 4, Min: 4, Max: 12},
		},
		Variants: []lab.Variant{
			{ID: "average", Label: "Nhìn thời gian trung bình", Kind: "naive"},
			{ID: "short", Label: "Nhìn p99, mỗi mức chạy 2 giây", Kind: "naive"},
			{ID: "steady", Label: "Nhìn p99, mỗi mức chạy 2 phút, chừa 20%", Kind: "solution"},
		},
		Run: runCapacity,
	}, lessonFS, "lesson/capacity"))
}

// percentile: q = 0,99 nghĩa là 99% số đo nhỏ hơn hoặc bằng giá trị này.
func percentile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	return s[min(len(s)-1, int(q*float64(len(s))))]
}

// ---------- bài 1 ----------

func runOmission(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		length  = 20_000.0 // ms
		service = 1.0
		frozeAt = 10_000.0
	)
	gap, unfreeze := 1000/float64(p["rps"]), frozeAt+float64(p["freeze_ms"])
	free := 0.0 // server làm từng cái một, rảnh từ lúc này
	serve := func(at float64) (done float64) {
		start := max(at, free)
		if start >= frozeAt && start < unfreeze {
			start = unfreeze
		}
		free = start + service
		return free
	}
	var measured []float64
	for due, now := 0.0, 0.0; due < length; due += gap {
		if variant == "open" {
			measured = append(measured, serve(due)-due) // tính từ lúc người dùng bấm, dù server đang kẹt
			continue
		}
		now = max(now, due)
		if now >= length {
			break
		}
		due = now // đang kẹt thì không gửi gì, các lượt trong lúc đó coi như chưa từng có
		done := serve(now)
		measured = append(measured, done-now)
		now = done
	}
	p99, worst := percentile(measured, 0.99), slices.Max(measured)
	// Sự thật: người dùng tới đều đặn, ai tới trong lúc đứng hình cũng phải chờ.
	slow := 0
	for _, x := range measured {
		if x > 100 {
			slow++
		}
	}
	em.Logf("Ghi nhận %d request: p50 %.0f ms, p99 %.0f ms, lâu nhất %.0f ms", len(measured), percentile(measured, 0.5), p99, worst)
	good := p99 > float64(p["freeze_ms"])/4
	summary := fmt.Sprintf("Đúng: p99 = %.0f ms, nhìn vào là biết có chuyện.", p99)
	if !good {
		summary = fmt.Sprintf("Sai: báo p99 = %.0f ms, trong khi server vừa đứng hình %d ms.", p99, p["freeze_ms"])
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "p99", Label: "p99 báo cáo", Value: p99, Unit: "ms", Bad: !good},
		{Key: "slow", Label: "Request chậm ghi nhận được", Value: float64(slow), Bad: !good},
		{Key: "count", Label: "Tổng request đã gửi", Value: float64(len(measured))},
	}}, nil
}

// ---------- bài 2 ----------

const slo = 200.0 // ms

// simulate cho request tới ngẫu nhiên với tốc độ rps, vào một hàng chung trước các worker. Trả thời gian của từng request.
func simulate(rps, workers int, seconds float64, seed uint64) []float64 {
	rng := rand.New(rand.NewPCG(seed, uint64(rps)))
	free := make([]float64, workers)
	out := make([]float64, 0, int(float64(rps)*seconds))
	for t := 0.0; t < seconds*1000; t += rng.ExpFloat64() * 1000 / float64(rps) {
		w := 0
		for i := range free {
			if free[i] < free[w] {
				w = i
			}
		}
		free[w] = max(t, free[w]) + 20*rng.ExpFloat64()
		out = append(out, free[w]-t)
	}
	return out
}

func mean(xs []float64) (m float64) {
	for _, x := range xs {
		m += x / float64(len(xs))
	}
	return m
}

func runCapacity(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers := p["workers"]
	ceiling := workers * 50 // mỗi worker 20 ms một request
	seconds := 120.0
	if variant == "short" {
		seconds = 2
	}
	chosen := 0
	for pct := 30; pct <= 150; pct += 2 { // tăng dần từ 30% tới 150% trần lý thuyết
		if ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		rps := ceiling * pct / 100
		lat := simulate(rps, workers, seconds, 7)
		avg, p99 := mean(lat), percentile(lat, 0.99)
		if pct%20 == 0 {
			em.Logf("%d request/giây: trung bình %.0f ms, p99 %.0f ms", rps, avg, p99)
		}
		pass := p99 < slo
		if variant == "average" {
			pass = avg < slo
		}
		if !pass {
			break
		}
		chosen = rps
	}
	if variant == "steady" {
		chosen = chosen * 8 / 10
	}
	real := percentile(simulate(chosen, workers, 600, 99), 0.99)
	em.Logf("Kết luận: chịu được %d request/giây. Chạy thật 10 phút ở mức đó: p99 = %.0f ms", chosen, real)
	good := real < slo
	summary := fmt.Sprintf("Đúng: cam kết %d request/giây, chạy thật p99 = %.0f ms.", chosen, real)
	if !good {
		summary = fmt.Sprintf("Sai: cam kết %d request/giây, chạy thật p99 = %.0f ms.", chosen, real)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "chosen", Label: "Mức đã cam kết", Value: float64(chosen), Unit: "request/giây"},
		{Key: "real", Label: "p99 khi chạy thật", Value: real, Unit: "ms", Bad: !good},
		{Key: "ceiling", Label: "Trần lý thuyết", Value: float64(ceiling), Unit: "request/giây"},
	}}, nil
}

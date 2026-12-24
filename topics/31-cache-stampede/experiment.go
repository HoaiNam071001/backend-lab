// Package stampede: chủ đề 31. Một key hết hạn, hàng nghìn request cùng lao vào database.
package stampede

import (
	"context"
	"embed"
	"fmt"
	"math/rand/v2"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "31", ID: "hot-key", Order: 1, Badge: "Một key nóng",
		Title:       "Cache hết hạn, database sập",
		Description: "Trang chủ đọc một key từ cache. Key sống 1 giây, tính lại mất 0,3 giây. (Mô phỏng 10 giây bằng thời gian ảo)",
		Params: []lab.Param{
			{Key: "rps", Label: "Request mỗi giây", Default: 1000, Min: 200, Max: 10000},
			{Key: "load_ms", Label: "Tính lại mất (ms)", Default: 300, Min: 150, Max: 900},
			{Key: "servers", Label: "Số server", Default: 5, Min: 1, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "plain", Label: "Không có trong cache thì đọc database", Kind: "naive"},
			{ID: "singleflight", Label: "Singleflight trên mỗi server", Kind: "solution"},
			{ID: "lock", Label: "Một khóa chung trên Redis", Kind: "solution"},
			{ID: "stale", Label: "Trả bản cũ, tính lại ở phía sau", Kind: "solution"},
		},
		Run: runHotKey,
	}, lessonFS, "lesson/hot-key"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "31", ID: "same-ttl", Order: 2, Badge: "Nhiều key",
		Title:       "Mười nghìn key cùng hết hạn một lúc",
		Description: "Deploy xong nạp sẵn cache cho mọi sản phẩm, tất cả sống 5 phút. (Mô phỏng 30 phút)",
		Params: []lab.Param{
			{Key: "keys", Label: "Số key", Default: 10000, Min: 5000, Max: 100000},
			{Key: "jitter", Label: "Xê dịch hạn (± %)", Help: "Chỉ dùng cho bản có jitter", Default: 20, Min: 15, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "same", Label: "Mọi key sống đúng 5 phút", Kind: "naive"},
			{ID: "jitter", Label: "Mỗi key sống lệch nhau một chút", Kind: "solution"},
		},
		Run: runSameTTL,
	}, lessonFS, "lesson/same-ttl"))
}

const dbLimit = 20 // database chịu được chừng này câu nặng cùng lúc

func runHotKey(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		seconds = 10
		ttl     = 1000.0 // ms
	)
	load := float64(p["load_ms"])
	servers := p["servers"]
	freshUntil := ttl // cache chung, lúc đầu đang còn mới
	var ends []float64
	flight := make([]float64, servers) // server i đang tính lại, xong lúc nào
	peak, queries, longest := 0, 0, 0.0
	settle := func(now float64) { // các lần tính lại đã xong thì ghi vào cache
		keep := ends[:0]
		for _, e := range ends {
			if e <= now {
				freshUntil = max(freshUntil, e+ttl)
			} else {
				keep = append(keep, e)
			}
		}
		ends = keep
	}
	query := func(now float64) float64 {
		ends = append(ends, now+load)
		queries++
		peak = max(peak, len(ends))
		return now + load
	}
	n := p["rps"] * seconds
	for i := range n {
		now := float64(i) * seconds * 1000 / float64(n)
		settle(now)
		if now < freshUntil {
			continue
		}
		wait := 0.0
		at := 0 // khóa chung: coi như cả hệ thống chỉ có một chỗ xếp hàng
		if variant == "singleflight" {
			at = i % servers
		}
		if variant == "plain" {
			wait = query(now) - now
		} else {
			if flight[at] <= now {
				flight[at] = query(now)
			}
			if variant != "stale" { // có bản cũ thì khỏi chờ
				wait = flight[at] - now
			}
		}
		longest = max(longest, wait)
	}
	em.Logf("%d request, %d câu query. Lúc đông nhất: %d câu cùng chạy. Chờ lâu nhất: %.0f ms", n, queries, peak, longest)
	good := peak <= dbLimit
	summary := fmt.Sprintf("Đúng: nhiều nhất %d câu query cùng lúc.", peak)
	if !good {
		summary = fmt.Sprintf("Sai: %d câu query giống hệt nhau cùng chạy, database chỉ chịu được %d.", peak, dbLimit)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "peak", Label: "Query cùng lúc, đông nhất", Value: float64(peak), Bad: !good},
		{Key: "queries", Label: "Tổng số query", Value: float64(queries)},
		{Key: "wait", Label: "Request chờ lâu nhất", Value: longest, Unit: "ms"},
	}}, nil
}

func runSameTTL(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		ttl     = 300 // giây
		minutes = 30
	)
	rng := rand.New(rand.NewPCG(1, 2))
	reloads := make([]int, minutes*60)
	for k := range p["keys"] {
		// Nạp sẵn trong 5 giây sau khi deploy. Hết hạn là có người đọc ngay, nên nạp lại ngay.
		for t := k % 5; ; {
			life := ttl
			if variant == "jitter" {
				spread := ttl * p["jitter"] / 100
				life += rng.IntN(2*spread+1) - spread
			}
			if t += life; t >= len(reloads) {
				break
			}
			reloads[t]++
		}
	}
	peak, at, total := 0, 0, 0
	for t, n := range reloads {
		total += n
		if n > peak {
			peak, at = n, t
		}
	}
	avg := float64(total) / float64(len(reloads))
	em.Logf("Trung bình %.0f query/giây. Giây đông nhất: %d query, vào phút %d:%02d", avg, peak, at/60, at%60)
	good := peak <= p["keys"]/50
	summary := fmt.Sprintf("Đúng: giây đông nhất chỉ %d query.", peak)
	if !good {
		summary = fmt.Sprintf("Sai: trung bình có %.0f query/giây, nhưng cứ 5 phút lại có một giây %d query.", avg, peak)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "peak", Label: "Giây đông nhất", Value: float64(peak), Unit: "query", Bad: !good},
		{Key: "avg", Label: "Trung bình", Value: avg, Unit: "query/giây"},
	}}, nil
}

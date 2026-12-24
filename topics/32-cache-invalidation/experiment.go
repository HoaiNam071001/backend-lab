// Package invalidation: chủ đề 32. Cập nhật database rồi thì làm gì với cache: ghi đè, xóa trước, xóa sau, hay so phiên bản.
package invalidation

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
		Topic: "32", ID: "race", Order: 1, Badge: "Thứ tự",
		Title:       "Giá mới trong database, giá cũ trong cache",
		Description: "Hai người sửa giá, ba người xem, tất cả gần như cùng lúc. Xong xuôi hết thì cache có khớp không? (Mô phỏng)",
		Params:      []lab.Param{{Key: "rounds", Label: "Số lần thử", Default: 20000, Min: 5000, Max: 200000}},
		Variants: []lab.Variant{
			{ID: "update-cache", Label: "Ghi database rồi ghi luôn cache", Kind: "naive"},
			{ID: "delete-first", Label: "Xóa cache rồi ghi database", Kind: "naive"},
			{ID: "delete-after", Label: "Ghi database rồi xóa cache", Kind: "naive"},
			{ID: "version", Label: "Cache chỉ nhận bản mới hơn", Kind: "solution"},
		},
		Run: runRace,
	}, lessonFS, "lesson/race"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "32", ID: "lost", Order: 2, Badge: "Lệnh xóa bị mất",
		Title:       "Redis chớp một cái, giá sai cả tuần",
		Description: "Ghi database xong, gọi xóa cache thì mạng lỗi. Ai sẽ sửa? (Mô phỏng 24 giờ)",
		Params: []lab.Param{
			{Key: "updates", Label: "Số lần sửa giá", Default: 2000, Min: 200, Max: 20000},
			{Key: "fail_every", Label: "Cứ mấy lần thì lệnh xóa bị mất", Default: 100, Min: 10, Max: 200},
			{Key: "ttl_s", Label: "Hạn của key (giây)", Help: "Chỉ dùng cho bản có hạn", Default: 60, Min: 10, Max: 60},
		},
		Variants: []lab.Variant{
			{ID: "delete-only", Label: "Chỉ xóa, key không có hạn", Kind: "naive"},
			{ID: "ttl", Label: "Xóa, và key nào cũng có hạn", Kind: "solution"},
			{ID: "queue", Label: "Ghi việc cần xóa vào database, thử lại tới khi được", Kind: "solution"},
		},
		Run: runLost,
	}, lessonFS, "lesson/lost"))
}

// ---------- bài 1 ----------

// step là một thao tác, xảy ra vào một thời điểm.
type step struct {
	at float64
	do func()
}

func runRace(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	rng := rand.New(rand.NewPCG(1, 2))
	// Mỗi thao tác mất 1 đến 3 ms, thỉnh thoảng khựng lại vài chục ms.
	delay := func() float64 {
		if rng.IntN(50) == 0 {
			return 20 + 40*rng.Float64()
		}
		return 1 + 2*rng.Float64()
	}
	stale := 0
	for round := range p["rounds"] {
		if round%5000 == 0 && ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		db := 0     // giá trong database, cũng là số phiên bản: 0, 1, 2
		cache := -1 // -1 là không có trong cache
		seen := -1  // phiên bản lớn nhất cache từng thấy, chỉ bản version dùng
		put := func(v int) {
			if variant == "version" && v < seen {
				return // bản cũ tới muộn, bỏ
			}
			cache, seen = v, max(seen, v)
		}
		if rng.IntN(2) == 0 {
			put(0)
		}
		var steps []step
		add := func(at float64, do func()) { steps = append(steps, step{at, do}) }
		for range 2 { // hai người sửa giá
			start := 20 * rng.Float64()
			mine := 0
			write := func() { db++; mine = db }
			a, b := start+delay(), 0.0
			b = a + delay()
			switch variant {
			case "delete-first":
				add(a, func() { cache = -1 })
				add(b, write)
			case "delete-after":
				add(a, write)
				add(b, func() { cache = -1 })
			default: // update-cache và version
				add(a, write)
				add(b, func() { put(mine) })
			}
		}
		for range 3 { // ba người xem: thiếu trong cache thì đọc database rồi cất vào cache
			t := 40 * rng.Float64()
			miss, got := false, 0
			add(t, func() { miss = cache < 0 })
			t += delay()
			add(t, func() { got = db })
			add(t+delay(), func() {
				if miss {
					put(got)
				}
			})
		}
		slices.SortStableFunc(steps, func(x, y step) int {
			if x.at < y.at {
				return -1
			}
			return 1
		})
		for _, s := range steps {
			s.do()
		}
		if cache >= 0 && cache != db {
			stale++
		}
	}
	rate := 1e6 * float64(stale) / float64(p["rounds"])
	em.Logf("%d/%d lần cache kẹt lại với giá cũ, dù mọi việc đã xong", stale, p["rounds"])
	good := stale == 0
	summary := "Đúng: xong xuôi thì cache luôn khớp với database."
	if !good {
		summary = fmt.Sprintf("Sai: %d lần cache giữ giá cũ, và sẽ giữ mãi tới khi có người sửa tiếp.", stale)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "stale", Label: "Lần cache kẹt giá cũ", Value: float64(stale), Bad: !good},
		{Key: "ppm", Label: "Tính trên 1 triệu lần", Value: rate, Bad: !good},
	}}, nil
}

// ---------- bài 2 ----------

func runLost(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		products = 1000
		day      = 24 * 3600
		relay    = 1 // giây: tiến trình đọc hàng đợi chạy mỗi giây một lần
	)
	rng := rand.New(rand.NewPCG(1, 2))
	when := make([]int, p["updates"])
	for i := range when {
		when[i] = rng.IntN(day)
	}
	slices.Sort(when)
	wrongSince := map[int]int{} // sản phẩm → từ lúc nào cache bắt đầu sai
	longest, total, lost := 0, 0, 0
	fix := func(product, now int) {
		if since, ok := wrongSince[product]; ok {
			longest, total = max(longest, now-since), total+now-since
			delete(wrongSince, product)
		}
	}
	for i, now := range when {
		product := rng.IntN(products)
		if (i+1)%p["fail_every"] != 0 {
			fix(product, now) // lệnh xóa lần này sửa luôn lỗi còn sót từ lần trước
			continue
		}
		lost++
		if _, already := wrongSince[product]; !already {
			wrongSince[product] = now
		}
		switch variant {
		case "ttl":
			fix(product, now+p["ttl_s"]) // hết hạn thì tự đọc lại
		case "queue":
			fix(product, now+relay)
		}
	}
	still := len(wrongSince)
	for product := range wrongSince {
		fix(product, day)
	}
	em.Logf("%d lệnh xóa bị mất. Cuối ngày còn %d sản phẩm hiện giá sai", lost, still)
	good := longest <= 60
	summary := fmt.Sprintf("Đúng: giá sai lâu nhất %d giây rồi tự hết.", longest)
	if !good {
		summary = fmt.Sprintf("Sai: có giá sai suốt %.1f giờ, cuối ngày còn %d sản phẩm chưa ai sửa.", float64(longest)/3600, still)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "longest", Label: "Giá sai lâu nhất", Value: float64(longest), Unit: "giây", Bad: !good},
		{Key: "still", Label: "Cuối ngày còn sai", Value: float64(still), Unit: "sản phẩm", Bad: still > 0},
		{Key: "lost", Label: "Lệnh xóa bị mất", Value: float64(lost)},
	}}, nil
}

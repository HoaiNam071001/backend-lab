// Package replicalag: chủ đề 41. Đọc từ bản sao thì nhẹ cho database chính, nhưng bản sao luôn chậm hơn một chút.
package replicalag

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
	spike := lab.Param{Key: "spike_ms", Label: "Lúc nghẽn, bản sao trễ (ms)", Default: 5000, Min: 2000, Max: 30000}
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "41", ID: "own-write", Order: 1, Badge: "Đọc thứ mình vừa ghi",
		Title:       "Vừa đổi tên xong, tải lại vẫn thấy tên cũ",
		Description: "Ghi vào database chính, đọc từ bản sao. Bản sao thường trễ 50 ms, thỉnh thoảng nghẽn vài giây. (Mô phỏng 10 phút)",
		Params: []lab.Param{spike,
			{Key: "wps", Label: "Lần ghi mỗi giây", Help: "Mỗi lần ghi đi kèm 10 lần đọc, trong đó 1 lần của chính người vừa ghi", Default: 20, Min: 5, Max: 200},
		},
		Variants: []lab.Variant{
			{ID: "replica", Label: "Đọc luôn từ bản sao", Kind: "naive"},
			{ID: "sticky-1s", Label: "Ghi xong thì đọc bản chính trong 1 giây", Kind: "naive"},
			{ID: "wait-lsn", Label: "Hỏi bản sao đã chạy tới chỗ tôi ghi chưa", Kind: "solution"},
		},
		Run: runOwnWrite,
	}, lessonFS, "lesson/own-write"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "41", ID: "backwards", Order: 2, Badge: "Thời gian chạy lùi",
		Title:       "Bình luận hiện ra, tải lại thì biến mất",
		Description: "Hai bản sao, một nhanh một chậm. Mỗi lần tải trang lại trúng một cái khác nhau. (Mô phỏng)",
		Params: []lab.Param{spike,
			{Key: "users", Label: "Số người xem", Default: 1000, Min: 100, Max: 20000},
		},
		Variants: []lab.Variant{
			{ID: "round-robin", Label: "Chia đều cho các bản sao", Kind: "naive"},
			{ID: "pin", Label: "Mỗi người luôn đọc cùng một bản sao", Kind: "solution"},
		},
		Run: runBackwards,
	}, lessonFS, "lesson/backwards"))
}

// ---------- bài 1 ----------

func runOwnWrite(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const length = 600_000 // ms
	rng := rand.New(rand.NewPCG(1, 2))
	// Mỗi phút bản sao nghẽn 6 giây: ai đó chạy báo cáo nặng, hoặc một lần UPDATE cả bảng.
	lagAt := func(t int) int {
		if t%60_000 >= 30_000 && t%60_000 < 36_000 {
			return p["spike_ms"]
		}
		return 50
	}
	n := p["wps"] * length / 1000
	commit := make([]int, n) // commit[i] là giờ của lần ghi thứ i. Vị trí i đóng vai LSN
	for i := range commit {
		commit[i] = i * length / n
	}
	// applied: tới giờ t, bản sao đã chạy xong bao nhiêu lần ghi.
	applied := func(t int) int { i, _ := slices.BinarySearch(commit, t-lagAt(t)+1); return i }

	stale, primary, reads := 0, 0, 0
	for i, at := range commit {
		reads += 10 // 9 lần của người khác: thấy cũ một chút cũng được, luôn đọc bản sao
		readAt := at + 100 + rng.IntN(3000)
		if rng.IntN(4) != 0 {
			readAt = at + 100 + rng.IntN(300) // phần lớn tải lại trang ngay
		}
		upToDate := applied(readAt) > i
		switch variant {
		case "sticky-1s":
			if readAt-at < 1000 {
				primary++
				continue
			}
		case "wait-lsn":
			if !upToDate { // bản sao chưa tới, thì hỏi bản chính
				primary++
				continue
			}
		}
		if !upToDate {
			stale++
		}
	}
	pct := 100 * float64(primary) / float64(reads)
	em.Logf("%d lần ghi. %d lần người ta không thấy thứ mình vừa ghi. %.1f%% lượt đọc phải nhờ bản chính", n, stale, pct)
	good := stale == 0
	summary := fmt.Sprintf("Đúng: ai cũng thấy thứ mình vừa ghi, chỉ %.1f%% lượt đọc phải nhờ bản chính.", pct)
	if !good {
		summary = fmt.Sprintf("Sai: %d lần lưu xong, tải lại vẫn thấy dữ liệu cũ.", stale)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "stale", Label: "Không thấy thứ mình vừa ghi", Value: float64(stale), Unit: "lần", Bad: !good},
		{Key: "primary", Label: "Lượt đọc phải nhờ bản chính", Value: pct, Unit: "%"},
	}}, nil
}

// ---------- bài 2 ----------

func runBackwards(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	rng := rand.New(rand.NewPCG(1, 2))
	lag := []int{50, p["spike_ms"]} // bản sao nhanh và bản sao đang nghẽn
	next, back, never := 0, 0, 0
	for u := range p["users"] {
		// Bình luận được đăng lúc 0. Mỗi người tải trang vài lần, cách nhau khoảng 0,5 giây.
		seen, vanished := false, false
		t := rng.IntN(500)
		for range 5 {
			replica := u % len(lag)
			if variant == "round-robin" {
				replica = next % len(lag)
				next++
			}
			visible := t >= lag[replica]
			vanished = vanished || seen && !visible
			seen = seen || visible
			t += 300 + rng.IntN(400)
		}
		if vanished {
			back++
		}
		if !seen {
			never++
		}
	}
	em.Logf("%d người xem: %d người thấy bình luận rồi lại mất, %d người chưa thấy lần nào", p["users"], back, never)
	good := back == 0
	summary := "Đúng: đã thấy rồi thì không bao giờ mất."
	if !good {
		summary = fmt.Sprintf("Sai: %d người thấy bình luận hiện ra rồi biến mất.", back)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "back", Label: "Thấy rồi lại mất", Value: float64(back), Unit: "người", Bad: !good},
		{Key: "never", Label: "Chưa thấy trong 5 lần tải", Value: float64(never), Unit: "người"},
	}}, nil
}

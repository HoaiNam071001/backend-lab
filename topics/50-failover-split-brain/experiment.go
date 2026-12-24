// Package failover: chủ đề 50. Mạng bị cắt đôi: ai được ghi, và khi nào nên chuyển máy.
package failover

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
		Topic: "50", ID: "split", Order: 1, Badge: "Split-brain",
		Title:       "Hai database cùng nghĩ mình là chính",
		Description: "Ba máy A, B, C. A đang là chính. Mạng giữa A và hai máy kia đứt 43 giây, nhưng khách vẫn vào được cả hai phía. (Mô phỏng)",
		Params: []lab.Param{
			{Key: "cut_s", Label: "Mạng đứt trong (giây)", Default: 43, Min: 20, Max: 300},
			{Key: "wps", Label: "Lần ghi mỗi giây, mỗi phía", Default: 10, Min: 1, Max: 200},
		},
		Variants: []lab.Variant{
			{ID: "promote", Label: "Không thấy A thì B tự lên", Kind: "naive"},
			{ID: "lease", Label: "Bầu theo đa số, A tự xuống khi mất đa số", Kind: "naive"},
			{ID: "majority", Label: "Như trên, và mỗi lần ghi cần đa số xác nhận", Kind: "solution"},
		},
		Run: runSplit,
	}, lessonFS, "lesson/split"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "50", ID: "detect", Order: 2, Badge: "Khi nào thì chuyển",
		Title:       "Giật mình chuyển máy lúc nửa đêm",
		Description: "Mỗi giây kiểm tra máy chính một lần, mạng rớt 2% số lần. Cuối ngày máy chính chết thật. (Mô phỏng 24 giờ)",
		Params: []lab.Param{
			{Key: "loss_pct", Label: "Lượt kiểm tra bị rớt (%)", Default: 2, Min: 1, Max: 5},
			{Key: "misses", Label: "Phải trượt liên tiếp mấy lần", Help: "Chỉ dùng cho bản nhiều nơi xác nhận", Default: 5, Min: 4, Max: 15},
		},
		Variants: []lab.Variant{
			{ID: "one-miss", Label: "Trượt một lần là chuyển", Kind: "naive"},
			{ID: "human", Label: "Gọi người dậy bấm nút", Kind: "naive"},
			{ID: "agree", Label: "Trượt nhiều lần liền, nhiều nơi cùng thấy", Kind: "solution"},
		},
		Run: runDetect,
	}, lessonFS, "lesson/detect"))
}

// ---------- bài 1 ----------

func runSplit(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		promoteAfter = 5 // B không thấy A trong 5 giây thì lên làm chính (B và C thấy nhau: 2 trên 3 phiếu)
		leaseFor     = 3 // A không liên lạc được với đa số trong 3 giây thì tự xuống. Phải ngắn hơn promoteAfter
	)
	wps := p["wps"]
	var onA, onB, both, refused, noPrimary int
	for t := range p["cut_s"] { // tính từ lúc mạng đứt
		bUp := t >= promoteAfter
		aUp, aAcks := true, true
		switch variant {
		case "lease":
			aUp = t < leaseFor
			aAcks = aUp // A báo thành công ngay khi ghi xong trên ổ đĩa của mình
		case "majority":
			aUp = t < leaseFor
			aAcks = false // không máy nào xác nhận, nên A không dám báo thành công
		}
		if aAcks {
			onA += wps
		} else {
			refused += wps
		}
		if bUp {
			onB += wps
		} else {
			refused += wps
		}
		if aUp && bUp {
			both++
		}
		if !aAcks && !bUp {
			noPrimary++
		}
	}
	// Mạng nối lại: hai lịch sử khác nhau, chỉ giữ được một. B có hai máy nên B thắng, phần chỉ nằm trên A bị bỏ.
	lost := onA
	em.Logf("Trong %d giây đứt mạng: A báo thành công %d lần ghi, B báo %d lần", p["cut_s"], onA, onB)
	em.Logf("%d giây có hai máy chính. %d lần ghi bị từ chối, khách biết là chưa xong", both, refused)
	if lost > 0 {
		em.Warnf("Mạng nối lại, giữ lịch sử của B: bỏ %d lần ghi mà A đã báo thành công", lost)
	}
	good := lost == 0 && both == 0
	summary := fmt.Sprintf("Đúng: không mất lần ghi nào đã báo thành công. Đổi lại, %d giây không ai ghi được.", noPrimary)
	if !good {
		summary = fmt.Sprintf("Sai: %d lần ghi đã báo thành công với khách rồi biến mất.", lost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Đã báo xong rồi mất", Value: float64(lost), Unit: "lần ghi", Bad: lost > 0},
		{Key: "both", Label: "Có hai máy chính", Value: float64(both), Unit: "giây", Bad: both > 0},
		{Key: "refused", Label: "Bị từ chối, khách biết", Value: float64(refused), Unit: "lần ghi"},
	}}, nil
}

// ---------- bài 2 ----------

func runDetect(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		day    = 24 * 3600
		diesAt = 23 * 3600 // máy chính chết thật lúc này
	)
	rng := rand.New(rand.NewPCG(1, 2))
	observers, misses, reaction := 1, 1, 0
	switch variant {
	case "human":
		misses, reaction = 5, 20*60 // tỉnh dậy, mở máy, đọc bảng theo dõi, bấm nút
	case "agree":
		observers, misses = 3, p["misses"]
	}
	streak := make([]int, observers)
	needless, down := 0, -1
	for t := range day {
		dead := t >= diesAt
		agree := 0
		for i := range streak {
			if dead || rng.IntN(100) < p["loss_pct"] {
				streak[i]++
			} else {
				streak[i] = 0
			}
			if streak[i] >= misses {
				agree++
			}
		}
		if agree*2 <= observers {
			continue
		}
		if dead {
			down = t - diesAt + 1 + reaction
			break
		}
		if variant != "human" { // người thì nhìn lại rồi thôi, máy thì chuyển luôn
			needless++
		}
		clear(streak)
	}
	em.Logf("Chuyển máy oan %d lần. Khi máy chính chết thật: %d giây sau mới có máy thay", needless, down)
	good := needless == 0 && down >= 0 && down <= 60
	summary := fmt.Sprintf("Đúng: không chuyển oan lần nào, chết thật thì %d giây là có máy thay.", down)
	if needless > 0 {
		summary = fmt.Sprintf("Sai: chuyển máy oan %d lần trong một ngày, mỗi lần là một đợt lỗi ngắn.", needless)
	} else if !good {
		summary = fmt.Sprintf("Sai: máy chết %d phút mới có máy thay.", down/60)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "needless", Label: "Chuyển máy oan", Value: float64(needless), Unit: "lần", Bad: needless > 0},
		{Key: "down", Label: "Chờ máy thay khi chết thật", Value: float64(down), Unit: "giây", Bad: down > 60},
	}}, nil
}

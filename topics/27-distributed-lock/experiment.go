// Package distlock: chủ đề 27. Khóa phân tán trên Redis: hết hạn khi đang làm, mở nhầm khóa người khác, và fencing token.
package distlock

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
	rounds := lab.Param{Key: "rounds", Label: "Số lần chạy", Default: 1000, Min: 200, Max: 20000}
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "27", ID: "expire", Order: 1, Badge: "Khóa hết hạn",
		Title:       "Hai người cùng nghĩ mình đang giữ khóa",
		Description: "Tiến trình giữ khóa bị chết hoặc bị đứng hình lâu hơn hạn của khóa. (Mô phỏng thời gian ảo)",
		Params: []lab.Param{rounds,
			{Key: "pause_every", Label: "Cứ mấy lần thì đứng hình một lần", Default: 50, Min: 5, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "no-ttl", Label: "Khóa không có hạn", Kind: "naive"},
			{ID: "ttl", Label: "Khóa có hạn 10 giây", Kind: "naive"},
			{ID: "fencing", Label: "Khóa có hạn + số thứ tự", Kind: "solution"},
		},
		Run: runExpire,
	}, lessonFS, "lesson/expire"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "27", ID: "unlock", Order: 2, Badge: "Mở khóa",
		Title:       "Mở nhầm khóa của người khác",
		Description: "Làm xong thì DEL khóa. Nhưng khóa đó còn là của mình không? (Mô phỏng thời gian ảo)",
		Params:      []lab.Param{rounds},
		Variants: []lab.Variant{
			{ID: "del", Label: "DEL thẳng", Kind: "naive"},
			{ID: "get-then-del", Label: "GET xem có phải của mình, rồi DEL", Kind: "naive"},
			{ID: "script", Label: "So và xóa trong một lệnh", Kind: "solution"},
		},
		Run: runUnlock,
	}, lessonFS, "lesson/unlock"))
}

const (
	ttl     = 10_000 // ms
	forever = 1 << 40
)

// lock là một key trên Redis. Giờ truyền vào từ ngoài, nên cả bài chạy trong chớp mắt.
type lock struct {
	owner   string
	expires int
	seq     int // số thứ tự tăng dần, mỗi lần cấp khóa một số mới
}

// acquire giống SET key owner NX PX ttl. Trả số thứ tự nếu lấy được.
func (l *lock) acquire(now int, owner string, ttl int) (token int, ok bool) {
	if l.owner != "" && now < l.expires {
		return 0, false
	}
	l.seq++
	l.owner, l.expires = owner, now+ttl
	return l.seq, true
}

func (l *lock) holder(now int) string {
	if now >= l.expires {
		return ""
	}
	return l.owner
}

// ---------- bài 1 ----------

// storage là nơi dữ liệu nằm. Có fencing thì nó nhớ số lớn nhất từng thấy và từ chối số nhỏ hơn.
type storage struct {
	value, maxToken int
	fencing         bool
}

func (s *storage) write(value, token int) bool {
	if s.fencing && token < s.maxToken {
		return false
	}
	s.value, s.maxToken = value, max(s.maxToken, token)
	return true
}

func runExpire(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	hold := ttl
	if variant == "no-ttl" {
		hold = forever
	}
	stuck, lost, blocked := 0, 0, 0
	for i := 1; i <= p["rounds"]; i++ {
		l, s := &lock{}, &storage{fencing: variant == "fencing"}
		pause, crash := i%p["pause_every"] == 0, i%p["pause_every"] == 1
		// A lấy khóa, đọc giá trị. Bình thường làm mất 2 giây.
		tokenA, _ := l.acquire(0, "A", hold)
		readA, doneA, want := s.value, 2_000, 2
		if pause {
			doneA = 30_000 // đứng hình 30 giây: GC, máy ảo bị dời chỗ, ổ đĩa treo
		}
		if crash {
			doneA, want = forever, 1 // chết hẳn, chỉ còn B
		} else if doneA < ttl {
			s.write(readA+1, tokenA)
			l.owner = "" // xong thì mở khóa
		}
		// B thử lấy khóa mỗi giây, chờ tối đa một phút.
		for now := 3_000; ; now += 1_000 {
			if now > 60_000 {
				stuck++
				want = -1
				break
			}
			if tokenB, ok := l.acquire(now, "B", hold); ok {
				s.write(s.value+1, tokenB)
				break
			}
			if doneA == now && variant == "no-ttl" { // khóa không hạn: A tỉnh dậy thì vẫn đang giữ khóa
				s.write(readA+1, tokenA)
				l.owner = ""
			}
		}
		if pause && variant != "no-ttl" { // A tỉnh dậy, tưởng mình còn giữ khóa
			if !s.write(readA+1, tokenA) {
				blocked++
				again, _ := l.acquire(doneA, "A", hold) // bị từ chối thì biết, làm lại từ đầu
				s.write(s.value+1, again)
			}
		}
		if want >= 0 && s.value != want {
			if lost++; lost == 1 {
				em.Warnf("Lần %d: A tỉnh dậy sau 30 giây và ghi đè kết quả của B", i)
			}
		}
	}
	em.Logf("%d lần kẹt quá một phút, %d lần mất dữ liệu, %d lần ghi muộn bị từ chối", stuck, lost, blocked)
	good := stuck == 0 && lost == 0
	summary := fmt.Sprintf("Đúng: không mất gì, %d lần ghi muộn bị từ chối.", blocked)
	if stuck > 0 {
		summary = fmt.Sprintf("Sai: %d lần khóa kẹt vĩnh viễn vì người giữ đã chết.", stuck)
	} else if lost > 0 {
		summary = fmt.Sprintf("Sai: %d lần dữ liệu mới bị ghi đè, dù ai cũng đã lấy khóa.", lost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "stuck", Label: "Khóa kẹt vĩnh viễn", Value: float64(stuck), Unit: "lần", Bad: stuck > 0},
		{Key: "lost", Label: "Ghi đè mất dữ liệu", Value: float64(lost), Unit: "lần", Bad: lost > 0},
		{Key: "blocked", Label: "Ghi muộn bị từ chối", Value: float64(blocked), Unit: "lần"},
	}}, nil
}

// ---------- bài 2 ----------

func runUnlock(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const network = 50 // ms cho mỗi lệnh gửi tới Redis
	rng := rand.New(rand.NewPCG(1, 2))
	overlap, late := 0, 0
	for range p["rounds"] {
		l := &lock{}
		l.acquire(0, "A", ttl)
		done := 8_000 + rng.IntN(4_000) // A làm mất 8 đến 12 giây, khóa hạn 10 giây
		if done >= ttl {
			late++
		}
		// B chờ sẵn: khóa hết hạn là lấy ngay, rồi làm trong 5 giây. Chỉ xảy ra nếu tới lúc đó A chưa mở khóa.
		at := func(now int) {
			if now >= ttl && l.holder(now) == "" {
				l.acquire(ttl, "B", ttl)
			}
		}
		send := done + network
		at(send)
		switch variant {
		case "del":
			l.owner, l.expires = "", 0
		case "get-then-del":
			mine := l.holder(send) == "A"
			at(send + network)
			if mine {
				l.owner, l.expires = "", 0
			}
		default: // script: so và xóa cùng lúc
			if l.holder(send) == "A" {
				l.owner, l.expires = "", 0
			}
		}
		// C tới ngay sau đó. B vẫn đang làm nếu B đã từng lấy được khóa.
		bWorking := l.seq == 2
		if _, ok := l.acquire(send+2*network, "C", ttl); ok && bWorking {
			overlap++
		}
	}
	em.Logf("%d lần A làm quá hạn. %d lần C vào được trong khi B còn đang làm", late, overlap)
	good := overlap == 0
	summary := "Đúng: chỉ chủ khóa mới mở được khóa."
	if !good {
		summary = fmt.Sprintf("Sai: %d lần A mở nhầm khóa của B, để C vào làm cùng lúc với B.", overlap)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "overlap", Label: "Hai người cùng làm", Value: float64(overlap), Unit: "lần", Bad: !good},
		{Key: "late", Label: "Lần A làm quá hạn", Value: float64(late), Unit: "lần"},
	}}, nil
}

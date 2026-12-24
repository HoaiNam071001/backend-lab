// Package configrollout: chủ đề 51. Phát tán cấu hình mà một file hỏng không làm sập cả hệ thống.
package configrollout

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "51", ID: "bad-file", Order: 1, Badge: "File hỏng",
		Title:       "File cấu hình phình gấp đôi",
		Description: "Bộ sinh cấu hình lỗi, xuất ra file quá lớn. Mọi server tự nạp file mới mỗi phút. (Mô phỏng thời gian ảo)",
		Params: []lab.Param{
			{Key: "servers", Label: "Số server", Default: 50, Min: 5, Max: 1000},
			{Key: "bad_min", Label: "File hỏng tồn tại trong (phút)", Default: 30, Min: 10, Max: 50},
			{Key: "restarts", Label: "Server khởi động lại lúc đó", Help: "Deploy, tự co giãn, máy hỏng...", Default: 20, Min: 1, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "crash", Label: "Tin file, vượt giới hạn thì panic", Kind: "naive"},
			{ID: "memory", Label: "Từ chối file hỏng, giữ bản cũ trong RAM", Kind: "naive"},
			{ID: "disk", Label: "Từ chối file hỏng, bản tốt lưu trên đĩa", Kind: "solution"},
		},
		Run: runBadFile,
	}, lessonFS, "lesson/bad-file"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "51", ID: "canary", Order: 2, Badge: "Canary",
		Title:       "Cấu hình hợp lệ nhưng sai",
		Description: "File đúng định dạng, đúng kích thước, chỉ là một luật chặn nhầm khách thật. Kiểm tra không bắt được. (Mô phỏng thời gian ảo)",
		Params: []lab.Param{
			{Key: "servers", Label: "Số server", Default: 200, Min: 20, Max: 2000},
			{Key: "block_pct", Label: "Luật mới chặn nhầm (%)", Default: 30, Min: 3, Max: 100},
			{Key: "human_min", Label: "Người trực phát hiện và lùi lại sau (phút)", Default: 20, Min: 5, Max: 60},
		},
		Variants: []lab.Variant{
			{ID: "all-at-once", Label: "Phát cho mọi server cùng lúc", Kind: "naive"},
			{ID: "fast-stages", Label: "Chia đợt nhưng không chờ xem", Kind: "naive"},
			{ID: "canary", Label: "Chia đợt, so lỗi rồi mới đi tiếp", Kind: "solution"},
		},
		Run: runCanary,
	}, lessonFS, "lesson/canary"))
}

// ---------- bài 1 ----------

const (
	maxRules    = 200 // bộ nhớ cấp sẵn trong server, vượt là không chạy được
	normalRules = 120
)

type config struct {
	version int
	rules   int
}

var errTooBig = errors.New("quá nhiều luật")

func validate(c config) error {
	switch {
	case c.rules == 0:
		return errors.New("file rỗng")
	case c.rules > maxRules:
		return fmt.Errorf("%w: %d, tối đa %d", errTooBig, c.rules, maxRules)
	}
	return nil
}

type server struct {
	active *config // nil: chưa có cấu hình nào dùng được, không phục vụ
	disk   *config // bản tốt gần nhất ghi ra đĩa, còn lại sau khi khởi động lại
}

// reload nạp file mới. Trả lỗi nếu file bị từ chối.
func (s *server) reload(c config, variant string) error {
	err := validate(c)
	if err == nil {
		s.active, s.disk = &c, &c
		return nil
	}
	switch variant {
	case "crash":
		s.active = nil // panic: bật lại, đọc đúng file đó, panic tiếp
	case "disk":
		if s.active == nil {
			s.active = s.disk // vừa khởi động lại: dùng bản tốt gần nhất
		}
	}
	return err // "memory": active giữ nguyên, nếu có
}

func runBadFile(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const minutes, badFrom = 60, 5
	badTo := min(badFrom+p["bad_min"], minutes)
	fleet := make([]*server, p["servers"])
	for i := range fleet {
		fleet[i] = &server{}
	}
	restarts := min(p["restarts"], len(fleet))
	var served, total, rejected int
	alertAt := -1
	for m := range minutes {
		if ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		file := config{version: m, rules: normalRules}
		if m >= badFrom && m < badTo {
			file.rules = normalRules * 2 // câu query sinh file trả về mỗi luật hai lần
		}
		switch m {
		case badFrom:
			em.Warnf("phút %d: file mới có %d luật, giới hạn %d", m, file.rules, maxRules)
		case badFrom + 5:
			for _, s := range fleet[:restarts] {
				s.active = nil // RAM mất sạch, đĩa còn
			}
			em.Logf("phút %d: %d server khởi động lại vì deploy", m, restarts)
		case badTo:
			em.Logf("phút %d: bộ sinh file đã sửa xong", m)
		}
		up := 0
		for _, s := range fleet {
			if err := s.reload(file, variant); err != nil {
				rejected++
				if alertAt < 0 && variant != "crash" {
					alertAt = m
					em.Warnf("phút %d: BÁO ĐỘNG, cấu hình bị từ chối: %v", m, err)
				}
			}
			if s.active != nil {
				up++
			}
		}
		served += up
		total += len(fleet)
		if m == badFrom+1 || m == badFrom+6 || m == badTo {
			em.Logf("phút %d: %d/%d server phục vụ được", m, up, len(fleet))
		}
	}
	pct := 100 * float64(served) / float64(total)
	good := served == total
	summary := "Đúng: không mất request nào, chạy bằng cấu hình cũ vài chục phút và có báo động."
	if !good {
		summary = fmt.Sprintf("Sai: chỉ %.1f%% request được phục vụ trong giờ đó.", pct)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "served", Label: "Request phục vụ được", Value: pct, Unit: "%", Bad: !good},
		{Key: "down", Label: "Số phút-server không phục vụ", Value: float64(total - served), Bad: !good},
		{Key: "rejected", Label: "Lần từ chối file hỏng", Value: float64(rejected)},
	}}, nil
}

// ---------- bài 2 ----------

func runCanary(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		minutes  = 60
		rps      = 200   // request mỗi server mỗi phút, đủ để đếm lỗi
		baseline = 0.005 // tỉ lệ lỗi bình thường
	)
	rng := rand.New(rand.NewPCG(1, 2))
	servers, block := p["servers"], float64(p["block_pct"])/100
	stages := []int{100}
	wait := 0 // số phút quan sát mỗi đợt
	switch variant {
	case "fast-stages":
		stages = []int{1, 10, 50, 100} // mỗi phút một đợt, không ai nhìn số liệu
		wait = 1
	case "canary":
		stages = []int{1, 10, 50, 100}
		wait = 5
	}
	count := func(n int, prob float64) int { // số request lỗi trong n request
		bad := 0
		for range n {
			if rng.Float64() < prob {
				bad++
			}
		}
		return bad
	}

	stage, sinceStage := 0, 0
	newBad, newAll, oldBad, oldAll := 0, 0, 0, 0
	blocked, total, peak, stoppedAt := 0, 0, 0, -1
	em.Logf("phút 0: đợt 1, %d%% server nhận cấu hình mới", stages[0])
	for m := range minutes {
		if ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		on := 0
		if stoppedAt < 0 {
			on = max(1, servers*stages[stage]/100)
		}
		peak = max(peak, on)
		nb := count(on*rps, baseline+block)
		ob := count((servers-on)*rps, baseline)
		blocked += int(float64(nb) * block / (baseline + block))
		total += servers * rps
		if stoppedAt >= 0 {
			continue
		}
		newBad, newAll, oldBad, oldAll = newBad+nb, newAll+on*rps, oldBad+ob, oldAll+(servers-on)*rps
		sinceStage++
		if m+1 >= p["human_min"] {
			stoppedAt = m + 1
			em.Warnf("phút %d: người trực thấy khách kêu, lùi cấu hình", stoppedAt)
			continue
		}
		if variant == "all-at-once" || sinceStage < wait {
			continue
		}
		if variant == "canary" {
			nr, or := float64(newBad)/float64(newAll), baseline
			if oldAll > 0 {
				or = float64(oldBad) / float64(oldAll)
			}
			em.Logf("phút %d: lỗi ở nhóm mới %.1f%%, nhóm cũ %.1f%%", m+1, 100*nr, 100*or)
			if nr > or+0.01 { // cao hơn nhóm cũ hơn 1 điểm phần trăm: dừng
				stoppedAt = m + 1
				em.Warnf("phút %d: tự động lùi cấu hình", stoppedAt)
				continue
			}
		}
		if stage < len(stages)-1 {
			stage++
			sinceStage, newBad, newAll, oldBad, oldAll = 0, 0, 0, 0, 0
			em.Logf("phút %d: đợt %d, %d%% server", m+1, stage+1, stages[stage])
		}
	}
	pct := 100 * float64(blocked) / float64(total)
	good := pct < 0.5
	summary := fmt.Sprintf("Đúng: dừng ở phút %d, chỉ %d server dính, %.2f%% request bị chặn nhầm.", stoppedAt, peak, pct)
	if !good {
		summary = fmt.Sprintf("Sai: %d server dính, chặn nhầm %d request (%.1f%% cả giờ đó).", peak, blocked, pct)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "blocked", Label: "Request bị chặn nhầm", Value: float64(blocked), Bad: !good},
		{Key: "pct", Label: "Trong tổng số", Value: pct, Unit: "%", Bad: !good},
		{Key: "peak", Label: "Server dính cao nhất", Value: float64(peak)},
		{Key: "stopped", Label: "Lùi lại ở phút", Value: float64(stoppedAt)},
	}}, nil
}

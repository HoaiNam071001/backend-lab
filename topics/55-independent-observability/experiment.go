// Package observability: chủ đề 55. Hệ thống giám sát chết cùng lúc với thứ nó giám sát, và cách tách ra.
package observability

import (
	"context"
	"embed"
	"fmt"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "55", ID: "blind", Order: 1, Badge: "Mù đúng lúc cần",
		Title:       "Dashboard trắng trơn giữa sự cố",
		Description: "Hệ thống giám sát hỏi service registry để biết server nào ở đâu. Hôm nay chính registry chết. (Mô phỏng thời gian ảo)",
		Params: []lab.Param{
			{Key: "services", Label: "Số dịch vụ được giám sát", Default: 20, Min: 2, Max: 500},
			{Key: "outage_min", Label: "Registry chết trong (phút)", Default: 30, Min: 5, Max: 45},
		},
		Variants: []lab.Variant{
			{ID: "live-lookup", Label: "Hỏi registry mỗi lần đo", Kind: "naive"},
			{ID: "shared-store", Label: "Nhớ địa chỉ, nhưng lưu số liệu chung hệ thống", Kind: "naive"},
			{ID: "independent", Label: "Nhớ địa chỉ, lưu số liệu riêng", Kind: "solution"},
		},
		Run: runBlind,
	}, lessonFS, "lesson/blind"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "55", ID: "silence", Order: 2, Badge: "Im lặng",
		Title:       "Không có cảnh báo nghĩa là khỏe?",
		Description: "Ba kiểu hỏng: trả lỗi, chết hẳn, và chính hệ thống giám sát chết. Luật cảnh báo nào kêu? (Mô phỏng thời gian ảo)",
		Params: []lab.Param{
			{Key: "beat_min", Label: "Quá mấy phút không thấy tín hiệu thì báo", Default: 3, Min: 1, Max: 15},
		},
		Variants: []lab.Variant{
			{ID: "threshold", Label: "Báo khi tỉ lệ lỗi vượt 5%", Kind: "naive"},
			{ID: "absent", Label: "Thêm: báo khi mất số liệu", Kind: "naive"},
			{ID: "dead-man", Label: "Thêm: nhịp tim gửi ra bên ngoài", Kind: "solution"},
		},
		Run: runSilence,
	}, lessonFS, "lesson/silence"))
}

// ---------- bài 1 ----------

func runBlind(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const minutes, from = 60, 10
	to := from + p["outage_min"]
	n := p["services"]
	var expected, got, afterwards int
	known := 0      // số địa chỉ monitor đang nhớ
	pageAt := -1    // phút người trực được gọi
	rootCause := -1 // phút nhìn thấy trên dashboard chính registry là nguyên nhân
	bufferable := 0 // số liệu đo được nhưng không ghi được vào kho chung
	for m := range minutes {
		if ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		registryUp := m < from || m >= to
		if registryUp {
			known = n
		} else if variant == "live-lookup" {
			known = 0 // hỏi không được thì coi như không có server nào
		}
		if m == from {
			em.Warnf("phút %d: registry chết, các dịch vụ bắt đầu lỗi dây chuyền", m)
		}
		scraped := known
		stored := scraped
		if variant == "shared-store" && !registryUp { // kho số liệu cũng tìm nhau qua registry
			stored = 0
			bufferable += scraped
		}
		if !registryUp {
			expected += n
			got += stored
			if stored > 0 && pageAt < 0 {
				pageAt = m
				em.Logf("phút %d: thấy lỗi tăng trên %d dịch vụ, gọi người trực", m, stored)
			}
			if stored > 0 && m >= from+2 && rootCause < 0 {
				rootCause = m
				em.Logf("phút %d: dashboard cho thấy registry chết trước, các dịch vụ khác chết sau", m)
			}
		} else if m >= to {
			afterwards += stored
		}
		if m == from+1 {
			em.Logf("phút %d: dashboard có số liệu của %d/%d dịch vụ", m, stored, n)
		}
	}
	if bufferable > 0 {
		em.Warnf("Đo được %d số liệu nhưng không có chỗ ghi: kho cũng dựa vào registry", bufferable)
	}
	if pageAt < 0 {
		em.Warnf("Người trực không nhận được gì. Khách hàng báo trước")
	}
	pct := 100 * float64(got) / float64(expected)
	good := pct >= 99
	summary := "Đúng: registry chết nhưng dashboard vẫn đủ số liệu để tìm nguyên nhân."
	if !good {
		summary = fmt.Sprintf("Sai: trong %d phút sự cố, dashboard chỉ có %.0f%% số liệu.", to-from, pct)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "data", Label: "Số liệu có được lúc sự cố", Value: pct, Unit: "%", Bad: !good},
		{Key: "page", Label: "Gọi người trực sau (phút, -1 là không gọi)", Value: float64(sinceOrNever(pageAt, from)), Bad: pageAt < 0},
		{Key: "cause", Label: "Thấy nguyên nhân sau (phút, -1 là không thấy)", Value: float64(sinceOrNever(rootCause, from)), Bad: rootCause < 0},
	}}, nil
}

func sinceOrNever(at, from int) int {
	if at < 0 {
		return -1
	}
	return at - from
}

// ---------- bài 2 ----------

// sample là số liệu đo được ở một phút. nil nghĩa là không đo được gì.
type sample struct{ errorPct float64 }

type fault struct {
	name        string
	service     func(m int) *sample // dịch vụ báo số liệu gì ở phút m
	monitorDies int                 // phút hệ thống giám sát chết, -1 là không chết
}

const faultAt, faultMinutes = 10, 60

func healthyUntilFault(after *sample) func(int) *sample {
	return func(m int) *sample {
		if m < faultAt {
			return &sample{0.2}
		}
		return after
	}
}

var faults = []fault{
	{"Dịch vụ trả lỗi 40%", healthyUntilFault(&sample{40}), -1},
	{"Dịch vụ chết hẳn, không báo số liệu nữa", healthyUntilFault(nil), -1},
	{"Hệ thống giám sát chết, rồi dịch vụ trả lỗi", healthyUntilFault(&sample{40}), faultAt},
}

// detect trả phút đầu tiên có người được gọi, -1 nếu không ai được gọi.
func detect(f fault, variant string, patience int) int {
	lastData, lastBeat := 0, 0
	for m := range faultMinutes {
		monitorUp := f.monitorDies < 0 || m < f.monitorDies
		if monitorUp {
			lastBeat = m // monitor tự gửi "tôi còn sống" ra một dịch vụ bên ngoài
			s := f.service(m)
			if s != nil {
				lastData = m
				if s.errorPct > 5 {
					return m
				}
			}
			if variant != "threshold" && m-lastData >= patience {
				return m // số liệu biến mất cũng là một tín hiệu
			}
		}
		// Bên ngoài: không nghe nhịp tim thì tự kêu. Không cần monitor còn sống.
		if variant == "dead-man" && m-lastBeat >= patience {
			return m
		}
	}
	return -1
}

func runSilence(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	caught, worst := 0, 0
	for _, f := range faults {
		at := detect(f, variant, p["beat_min"])
		if at < 0 {
			em.Warnf("%s: không ai được gọi, màn hình vẫn xanh", f.name)
			continue
		}
		caught++
		worst = max(worst, at-faultAt)
		em.Logf("%s: gọi người trực sau %d phút", f.name, at-faultAt)
	}
	good := caught == len(faults)
	summary := fmt.Sprintf("Đúng: cả %d kiểu hỏng đều có người được gọi, chậm nhất %d phút.", caught, worst)
	if !good {
		summary = fmt.Sprintf("Sai: chỉ phát hiện %d trong %d kiểu hỏng.", caught, len(faults))
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "caught", Label: "Kiểu hỏng phát hiện được", Value: float64(caught), Unit: fmt.Sprintf("/ %d", len(faults)), Bad: !good},
		{Key: "worst", Label: "Phát hiện chậm nhất", Value: float64(worst), Unit: "phút"},
	}}, nil
}

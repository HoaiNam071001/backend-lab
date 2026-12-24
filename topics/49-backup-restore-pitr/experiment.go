// Package pitr: chủ đề 49. Có backup chưa đủ: khôi phục về lúc nào được, và bản backup đó có dùng được không.
package pitr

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
		Topic: "49", ID: "drop-table", Order: 1, Badge: "Khôi phục",
		Title:       "Lỡ tay DROP TABLE lúc 3 giờ chiều",
		Description: "Mỗi phút có vài đơn hàng. Có người xóa nhầm cả bảng. Lấy lại được bao nhiêu? (Mô phỏng một ngày. Script chạy trên Postgres thật là pitr.sh)",
		Params: []lab.Param{
			{Key: "hour", Label: "Xóa nhầm lúc mấy giờ", Default: 15, Min: 4, Max: 23},
			{Key: "per_min", Label: "Đơn mỗi phút", Default: 5, Min: 1, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "replica", Label: "Có bản sao chạy song song", Kind: "naive"},
			{ID: "nightly", Label: "pg_dump mỗi đêm lúc 2 giờ", Kind: "naive"},
			{ID: "replay-all", Label: "Backup + WAL, chạy lại tới hết", Kind: "naive"},
			{ID: "pitr", Label: "Backup + WAL, dừng ngay trước lúc xóa", Kind: "solution"},
		},
		Run: runDropTable,
	}, lessonFS, "lesson/drop-table"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "49", ID: "verify", Order: 2, Badge: "Kiểm tra backup",
		Title:       "Job backup báo xanh, file thì rỗng",
		Description: "Có bốn kiểu hỏng lặp lại trong nhiều đêm. Cách kiểm tra nào phát hiện được? (Mô phỏng)",
		Params: []lab.Param{
			{Key: "nights", Label: "Số đêm", Default: 60, Min: 30, Max: 365},
		},
		Variants: []lab.Variant{
			{ID: "exit-code", Label: "Job chạy xong không báo lỗi", Kind: "naive"},
			{ID: "file-size", Label: "Có file, và file không quá nhỏ", Kind: "naive"},
			{ID: "restore", Label: "Mỗi đêm khôi phục thật rồi đếm dòng", Kind: "solution"},
		},
		Run: runVerify,
	}, lessonFS, "lesson/verify"))
}

// ---------- bài 1 ----------

// entry là một dòng trong WAL: nhật ký mọi thay đổi, theo đúng thứ tự.
type entry struct {
	minute int
	drop   bool // false là thêm một đơn
}

// replay chạy lại WAL lên một bản có sẵn orders đơn, từ phút from, dừng trước phút until.
func replay(orders int, wal []entry, from, until int) int {
	for _, e := range wal {
		switch {
		case e.minute < from || e.minute >= until:
		case e.drop:
			orders = 0
		default:
			orders++
		}
	}
	return orders
}

func runDropTable(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		before   = 10_000 // đơn có từ trước
		backupAt = 2 * 60
		theEnd   = 24 * 60
	)
	oops := p["hour"] * 60
	var wal []entry
	want := before
	for m := range oops {
		for range p["per_min"] {
			wal = append(wal, entry{minute: m})
			want++
		}
	}
	wal = append(wal, entry{minute: oops, drop: true})
	base := replay(before, wal, 0, backupAt) // bản chụp lúc 2 giờ sáng

	got := 0
	switch variant {
	case "replica":
		got = replay(before, wal, 0, theEnd) // bản sao làm theo mọi lệnh, kể cả DROP
		em.Log("Bản sao nhận lệnh DROP TABLE sau vài mili giây, và làm theo")
	case "nightly":
		got = base
		em.Logf("Bản dump lúc 2 giờ sáng có %d đơn. Sau đó thì không có gì", base)
	case "replay-all":
		got = replay(base, wal, backupAt, theEnd)
		em.Logf("Chạy lại %d dòng WAL, dòng cuối cùng chính là DROP TABLE", len(wal))
	case "pitr":
		got = replay(base, wal, backupAt, oops)
		em.Logf("recovery_target_time = '%02d:00', dừng ngay trước DROP TABLE", p["hour"])
	}
	lost := want - got
	em.Logf("Trước lúc xóa có %d đơn, lấy lại được %d", want, got)
	good := lost == 0
	summary := fmt.Sprintf("Đúng: lấy lại đủ %d đơn.", got)
	if !good {
		summary = fmt.Sprintf("Sai: mất %d đơn.", lost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Đơn bị mất", Value: float64(lost), Unit: fmt.Sprintf("/ %d", want), Bad: !good},
	}}, nil
}

// ---------- bài 2 ----------

// faults: đêm thứ mấy trong mỗi 10 đêm thì hỏng kiểu gì.
var faults = map[int]string{3: "file rỗng", 5: "thiếu một file WAL", 7: "mất khóa giải mã", 9: "thiếu bảng mới thêm"}

func runVerify(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	broken, caught := 0, 0
	missed := map[int]int{}
	for night := 1; night <= p["nights"]; night++ {
		kind := night % 10
		if faults[kind] == "" {
			continue
		}
		broken++
		// Lệnh dump lỗi giữa chừng trong một chuỗi lệnh nối bằng dấu | thì mã thoát vẫn là 0.
		alarm := variant == "restore" || variant == "file-size" && kind == 3
		if alarm {
			caught++
		} else {
			missed[kind]++
		}
	}
	for _, kind := range []int{3, 5, 7, 9} {
		if missed[kind] > 0 {
			em.Warnf("%s: %d đêm, không ai biết", faults[kind], missed[kind])
		}
	}
	good := caught == broken
	em.Logf("%d đêm, %d bản không dùng được, phát hiện %d", p["nights"], broken, caught)
	summary := fmt.Sprintf("Đúng: cả %d bản hỏng đều bị phát hiện ngay sáng hôm sau.", broken)
	if !good {
		summary = fmt.Sprintf("Sai: %d bản backup hỏng mà bảng theo dõi vẫn xanh.", broken-caught)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "missed", Label: "Bản hỏng không ai biết", Value: float64(broken - caught), Unit: fmt.Sprintf("/ %d", broken), Bad: !good},
		{Key: "green", Label: "Số đêm báo xanh", Value: float64(p["nights"] - caught), Unit: fmt.Sprintf("/ %d", p["nights"])},
	}}, nil
}

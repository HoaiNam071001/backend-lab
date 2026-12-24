// Package exactlyonce: chủ đề 30. "Đúng một lần" không có thật khi giao hàng, chỉ có thật ở kết quả.
package exactlyonce

import (
	"context"
	"embed"
	"fmt"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	params := []lab.Param{
		{Key: "messages", Label: "Số message", Default: 1000, Min: 100, Max: 100000},
		{Key: "crash_every", Label: "Cứ mấy message thì consumer chết", Default: 50, Min: 5, Max: 100},
	}
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "30", ID: "crash", Order: 1, Badge: "Cơ bản",
		Title:       "Chết giữa \"làm\" và \"báo đã làm\"",
		Description: "Consumer cộng tiền rồi lưu vị trí đã đọc. Hai việc, và server có thể chết ở giữa. (Kafka thu nhỏ)",
		Params:      params,
		Variants: []lab.Variant{
			{ID: "at-most-once", Label: "Lưu vị trí trước, làm sau", Kind: "naive"},
			{ID: "at-least-once", Label: "Làm trước, lưu vị trí sau", Kind: "naive"},
			{ID: "idempotent", Label: "Làm trước, và nhớ message nào đã làm", Kind: "solution"},
		},
		Run: runCrash,
	}, lessonFS, "lesson/crash"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "30", ID: "transaction", Order: 2, Badge: "Kafka transaction",
		Title:       "Transaction của Kafka che được tới đâu",
		Description: "Đọc từ topic A, tính toán, ghi ra topic B, và gửi email cho khách. (Kafka thu nhỏ)",
		Params:      params,
		Variants: []lab.Variant{
			{ID: "no-tx", Label: "Ghi ra B rồi lưu vị trí", Kind: "naive"},
			{ID: "tx-email", Label: "Kafka transaction, gửi email bên trong", Kind: "naive"},
			{ID: "tx-topic", Label: "Kafka transaction, email do consumer khác gửi có chống trùng", Kind: "solution"},
		},
		Run: runTransaction,
	}, lessonFS, "lesson/transaction"))
}

// ---------- bài 1 ----------

func runCrash(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n := p["messages"]
	applied := make([]int, n+1) // message i đã cộng tiền mấy lần
	seen := map[int]bool{}      // nằm cùng database với tiền, ghi trong cùng transaction
	apply := func(id int) {
		if variant == "idempotent" {
			if seen[id] {
				return
			}
			seen[id] = true
		}
		applied[id]++
	}
	offset, crashes := 0, 0 // offset: vị trí đã lưu trên Kafka
	crashed := map[int]bool{}
	for offset < n {
		id := offset + 1 // bật lên là đọc tiếp từ vị trí đã lưu
		crash := id%p["crash_every"] == 0 && !crashed[id]
		if crash {
			crashed[id] = true
			crashes++
		}
		if variant == "at-most-once" {
			offset = id
			if crash {
				continue
			}
			apply(id)
			continue
		}
		apply(id)
		if crash {
			continue // làm rồi, nhưng chưa kịp lưu vị trí
		}
		offset = id
	}
	lost, dup := 0, 0
	for _, c := range applied[1:] {
		if c == 0 {
			lost++
		}
		dup += max(0, c-1)
	}
	em.Logf("%d message, chết %d lần. Không được làm: %d. Làm hai lần: %d", n, crashes, lost, dup)
	good := lost == 0 && dup == 0
	summary := "Đúng: message có thể tới hai lần, nhưng tác dụng chỉ có một."
	if lost > 0 {
		summary = fmt.Sprintf("Sai: %d lần nạp tiền biến mất.", lost)
	} else if dup > 0 {
		summary = fmt.Sprintf("Sai: %d lần nạp tiền được cộng đôi.", dup)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Không được làm", Value: float64(lost), Bad: lost > 0},
		{Key: "dup", Label: "Làm hai lần", Value: float64(dup), Bad: dup > 0},
		{Key: "crashes", Label: "Lần consumer chết", Value: float64(crashes)},
	}}, nil
}

// ---------- bài 2 ----------

// topic là một partition: chỉ ghi thêm. Message thuộc transaction chưa commit thì người đọc read_committed không thấy.
type topic struct{ records []record }

type record struct {
	id int
	tx *tx // nil là ghi thường
}

type tx struct{ committed bool }

func (t *topic) append(id int, by *tx) { t.records = append(t.records, record{id, by}) }

// readCommitted trả các message nhìn thấy được, bỏ qua phần của transaction bị hủy.
func (t *topic) readCommitted() (ids []int) {
	for _, r := range t.records {
		if r.tx == nil || r.tx.committed {
			ids = append(ids, r.id)
		}
	}
	return ids
}

func extras(ids []int) (extra int) {
	seen := map[int]bool{}
	for _, id := range ids {
		if seen[id] {
			extra++
		}
		seen[id] = true
	}
	return extra
}

func runTransaction(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	var out topic
	var emails []int
	n, offset, crashes := p["messages"], 0, 0
	crashed := map[int]bool{}
	for offset < n {
		id := offset + 1
		crash := id%p["crash_every"] == 0 && !crashed[id]
		var t *tx
		if variant != "no-tx" {
			t = &tx{}
		}
		out.append(id, t)
		if variant != "tx-topic" {
			emails = append(emails, id) // email đã đi thì không thu về được
		}
		if crash {
			crashed[id] = true
			crashes++
			continue // chưa commit: vị trí đọc vẫn ở chỗ cũ
		}
		offset = id
		if t != nil {
			t.committed = true // vị trí đọc và message ở B có hiệu lực cùng một lúc
		}
	}
	visible := out.readCommitted()
	if variant == "tx-topic" { // consumer khác đọc B, dùng id message làm khóa chống trùng khi gọi dịch vụ email
		emails = visible
	}
	dupOut, dupMail := extras(visible), extras(emails)
	em.Logf("Chết %d lần. Topic B có %d bản ghi, người đọc thấy %d", crashes, len(out.records), len(visible))
	em.Logf("Trùng ở B: %d. Email gửi trùng: %d", dupOut, dupMail)
	good := dupOut == 0 && dupMail == 0 && len(visible) == n
	summary := "Đúng: B không trùng, khách chỉ nhận một email."
	switch {
	case dupOut > 0:
		summary = fmt.Sprintf("Sai: topic B có %d message trùng.", dupOut)
	case dupMail > 0:
		summary = fmt.Sprintf("Sai: topic B sạch, nhưng %d khách nhận hai email.", dupMail)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "dup_out", Label: "Trùng ở topic B", Value: float64(dupOut), Bad: dupOut > 0},
		{Key: "dup_mail", Label: "Email gửi trùng", Value: float64(dupMail), Bad: dupMail > 0},
		{Key: "crashes", Label: "Lần consumer chết", Value: float64(crashes)},
	}}, nil
}

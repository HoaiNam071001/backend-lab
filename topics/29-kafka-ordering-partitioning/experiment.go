// Package kafkaorder: chủ đề 29. Kafka chỉ giữ thứ tự trong một partition, và số partition quyết định chạy song song được tới đâu.
package kafkaorder

import (
	"context"
	"embed"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"strconv"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "29", ID: "order", Order: 1, Badge: "Thứ tự",
		Title:       "Đơn đã giao lại quay về \"đang đóng gói\"",
		Description: "Mỗi đơn hàng có 5 sự kiện phải xử lý đúng thứ tự. (Kafka thu nhỏ, thời gian ảo)",
		Params: []lab.Param{
			{Key: "orders", Label: "Số đơn hàng", Default: 1000, Min: 200, Max: 20000},
			{Key: "partitions", Label: "Số partition", Default: 6, Min: 3, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "no-key", Label: "Gửi không kèm key", Kind: "naive"},
			{ID: "goroutines", Label: "Có key, nhưng mỗi message một goroutine", Kind: "naive"},
			{ID: "by-key", Label: "Có key, xử lý lần lượt trong partition", Kind: "solution"},
		},
		Run: runOrder,
	}, lessonFS, "lesson/order"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "29", ID: "lag", Order: 2, Badge: "Consumer lag",
		Title:       "Thêm consumer mà hàng vẫn dài ra",
		Description: "Message tới nhanh hơn tốc độ xử lý. Thêm máy có giúp không? (Mô phỏng 1 phút)",
		Params: []lab.Param{
			{Key: "rate", Label: "Message mỗi giây", Default: 1000, Min: 700, Max: 1100},
			{Key: "consumers", Label: "Số consumer sau khi thêm", Default: 10, Min: 6, Max: 30},
		},
		Variants: []lab.Variant{
			{ID: "three", Label: "3 partition, 3 consumer", Kind: "naive"},
			{ID: "more-consumers", Label: "3 partition, thêm consumer", Kind: "naive"},
			{ID: "more-partitions", Label: "12 partition, thêm consumer", Kind: "solution"},
			{ID: "batch", Label: "3 partition, xử lý theo lô", Kind: "solution"},
		},
		Run: runLag,
	}, lessonFS, "lesson/lag"))
}

// partitionOf: cùng key thì luôn cùng partition. Kafka cũng làm vậy, chỉ khác hàm băm.
func partitionOf(key string, partitions int) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(partitions))
}

// ---------- bài 1 ----------

func runOrder(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		statuses = 5  // đặt, trả tiền, đóng gói, gửi, đã giao
		group    = 20 // từng nhóm 20 đơn đi qua các trạng thái cùng nhau
	)
	rng := rand.New(rand.NewPCG(1, 2))
	orders, parts := p["orders"], p["partitions"]
	busyUntil := make([]float64, parts) // mỗi partition có một consumer, làm lần lượt
	type state struct {
		at     float64
		status int
	}
	final := make([]state, orders) // database: ai ghi sau thì đè lên
	arrive, sent, last := 0.0, 0, 0.0
	for from := 0; from < orders; from += group {
		for status := 1; status <= statuses; status++ {
			for o := from; o < min(from+group, orders); o++ {
				arrive += 3 // ms
				part := partitionOf("don-"+strconv.Itoa(o), parts)
				if variant == "no-key" {
					part = sent % parts // chia đều, không quan tâm đơn nào
				}
				sent++
				work := 1 + 5*rng.Float64()
				if rng.IntN(50) == 0 {
					work = 200 // thỉnh thoảng có một message chậm
				}
				done := arrive + work
				if variant != "goroutines" {
					done = max(arrive, busyUntil[part]) + work
					busyUntil[part] = done
				}
				last = max(last, done)
				if done >= final[o].at {
					final[o] = state{done, status}
				}
			}
		}
	}
	wrong := 0
	for o, s := range final {
		if s.status != statuses {
			if wrong++; wrong == 1 {
				em.Warnf("Đơn %d đã giao xong, nhưng database ghi trạng thái thứ %d/%d", o, s.status, statuses)
			}
		}
	}
	em.Logf("%d sự kiện, %d partition, xong sau %.1f giây. %d đơn kết thúc sai trạng thái", sent, parts, last/1000, wrong)
	good := wrong == 0
	summary := fmt.Sprintf("Đúng: cả %d đơn đều kết thúc ở \"đã giao\".", orders)
	if !good {
		summary = fmt.Sprintf("Sai: %d đơn đã giao mà hệ thống hiện trạng thái cũ.", wrong)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "wrong", Label: "Đơn sai trạng thái cuối", Value: float64(wrong), Unit: fmt.Sprintf("/ %d", orders), Bad: !good},
	}}, nil
}

// ---------- bài 2 ----------

func runLag(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		perMsg  = 5.0 // ms: gọi database một lần cho mỗi message
		seconds = 60
	)
	partitions, consumers := 3, 3
	perSecond := 1000 / perMsg // một consumer làm được chừng này message mỗi giây
	switch variant {
	case "more-consumers":
		consumers = p["consumers"]
	case "more-partitions":
		partitions, consumers = 12, p["consumers"]
	case "batch":
		perSecond = 100 / (perMsg + 100*0.2) * 1000 // 100 message một lần ghi: 5 ms cố định + 0,2 ms mỗi message
	}
	working := min(partitions, consumers) // mỗi partition chỉ giao cho một consumer trong nhóm
	// Consumer giữ nhiều partition thì chia sức cho các partition đó.
	owned := make([]int, working)
	for i := range partitions {
		owned[i%working]++
	}
	lag := make([]float64, partitions)
	total := 0.0
	for s := 1; s <= seconds; s++ {
		total = 0
		for i := range lag {
			lag[i] = max(0, lag[i]+float64(p["rate"])/float64(partitions)-perSecond/float64(owned[i%working]))
			total += lag[i]
		}
		if s%20 == 0 {
			em.Logf("giây %d: còn %.0f message chưa xử lý", s, total)
		}
	}
	idle := consumers - working
	em.Logf("%d consumer, %d cái có việc, %d cái ngồi không", consumers, working, idle)
	good := total < float64(p["rate"])
	summary := fmt.Sprintf("Đúng: theo kịp, sau một phút chỉ còn %.0f message chờ.", total)
	if !good {
		summary = fmt.Sprintf("Sai: sau một phút tồn %.0f message, và còn tăng tiếp.", total)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "lag", Label: "Tồn lại sau 1 phút", Value: total, Unit: "message", Bad: !good},
		{Key: "capacity", Label: "Sức xử lý", Value: float64(working) * perSecond, Unit: "message/giây"},
		{Key: "idle", Label: "Consumer ngồi không", Value: float64(idle), Bad: idle > 0},
	}}, nil
}

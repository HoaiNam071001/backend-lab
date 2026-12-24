// Package inbox: chủ đề 24. Hàng đợi giao mỗi message ít nhất một lần. Bên nhận phải chịu được trùng, và chịu được message hỏng.
package inbox

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "24", ID: "duplicate", Order: 1, Badge: "Message trùng",
		Title:       "Một lần nạp tiền, cộng hai lần",
		Description: "Một phần ba message tới hai lần cách nhau, một phần ba tới hai consumer cùng một lúc.",
		Needs:       []string{"postgres"},
		Params:      []lab.Param{{Key: "messages", Label: "Số message", Default: 90, Min: 30, Max: 300}},
		Variants: []lab.Variant{
			{ID: "just-do-it", Label: "Nhận là cộng tiền", Kind: "naive"},
			{ID: "check-first", Label: "Xem đã xử lý chưa rồi mới làm", Kind: "naive"},
			{ID: "inbox", Label: "Bảng inbox có khóa duy nhất, cùng transaction", Kind: "solution"},
		},
		Run: runDuplicate,
	}, lessonFS, "lesson/duplicate"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "24", ID: "poison", Order: 2, Badge: "Message hỏng",
		Title:       "Một message hỏng chặn cả hàng",
		Description: "Message thứ 20 không bao giờ xử lý được. Vài message khác lỗi tạm thời, thử lại là xong. (Mô phỏng thời gian ảo)",
		Params: []lab.Param{
			{Key: "messages", Label: "Số message", Default: 200, Min: 50, Max: 5000},
			{Key: "flaky_every", Label: "Cứ mấy message thì có một lỗi tạm thời", Default: 15, Min: 3, Max: 30},
		},
		Variants: []lab.Variant{
			{ID: "retry-forever", Label: "Lỗi thì thử lại tới khi được", Kind: "naive"},
			{ID: "skip", Label: "Lỗi thì ghi log rồi bỏ qua", Kind: "naive"},
			{ID: "dead-letter", Label: "Thử vài lần, rồi chuyển sang hàng riêng", Kind: "solution"},
		},
		Run: runPoison,
	}, lessonFS, "lesson/poison"))
}

// ---------- bài 1 ----------

func handle(ctx context.Context, pool *pgxpool.Pool, variant string, id int) error {
	const credit = `UPDATE wallet SET balance = balance + 10`
	switch variant {
	case "just-do-it":
		_, err := pool.Exec(ctx, credit)
		return err
	case "check-first":
		var seen bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM seen WHERE id = $1)`, id).Scan(&seen); err != nil || seen {
			return err
		}
		time.Sleep(20 * time.Millisecond) // công việc khác. Người kia cũng vừa thấy "chưa xử lý"
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, credit); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO seen VALUES ($1)`, id)
			return err
		})
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Người tới sau đứng chờ ở đây, tới khi người trước COMMIT thì nhận 0 dòng.
		tag, err := tx.Exec(ctx, `INSERT INTO inbox VALUES ($1) ON CONFLICT DO NOTHING`, id)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		_, err = tx.Exec(ctx, credit)
		return err
	})
}

func runDuplicate(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "24", 4, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `
		CREATE TABLE wallet (balance int NOT NULL);
		INSERT INTO wallet VALUES (0);
		CREATE TABLE seen (id int);                -- không có khóa duy nhất
		CREATE TABLE inbox (id int PRIMARY KEY)`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, 4); err != nil {
		return lab.Result{}, err
	}
	n, delivered := p["messages"], 0
	for id := 1; id <= n; id++ {
		delivered++
		switch id % 3 {
		case 1: // bình thường
			err = handle(ctx, pool, variant, id)
		case 2: // xử lý xong, chưa kịp báo lại cho hàng đợi thì chết, nên bị giao lại
			delivered++
			if err = handle(ctx, pool, variant, id); err == nil {
				err = handle(ctx, pool, variant, id)
			}
		default: // consumer cũ bị coi là chết nhưng vẫn đang chạy, consumer mới nhận cùng message
			delivered++
			g, c := errgroup.WithContext(ctx)
			for range 2 {
				g.Go(func() error { return handle(c, pool, variant, id) })
			}
			err = g.Wait()
		}
		if err != nil {
			return lab.Result{}, err
		}
	}
	var balance int
	if err := pool.QueryRow(ctx, `SELECT balance FROM wallet`).Scan(&balance); err != nil {
		return lab.Result{}, err
	}
	extra := balance/10 - n
	em.Logf("%d message, được giao %d lần, cộng tiền %d lần", n, delivered, balance/10)
	good := extra == 0
	summary := fmt.Sprintf("Đúng: giao %d lần nhưng mỗi message chỉ có tác dụng một lần.", delivered)
	if !good {
		summary = fmt.Sprintf("Sai: cộng thừa %d lần.", extra)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "extra", Label: "Cộng thừa", Value: float64(extra), Unit: "lần", Bad: !good},
		{Key: "delivered", Label: "Số lần giao", Value: float64(delivered)},
	}}, nil
}

// ---------- bài 2 ----------

func runPoison(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		poison = 20
		work   = 10        // ms cho mỗi lần xử lý
		limit  = 3_600_000 // xem trong một giờ
		maxTry = 5
	)
	n := p["messages"]
	flaky := func(id int) bool { return id != poison && id%p["flaky_every"] == 0 }
	try := func(id, attempt int) bool { return id != poison && (!flaky(id) || attempt >= 3) } // lỗi tạm: lần thứ ba thì được
	now, done, dead, lost, tries := 0, 0, 0, 0, 0
	for id := 1; id <= n && now < limit; id++ {
		for attempt := 1; now < limit; attempt++ {
			tries++
			now += work
			if try(id, attempt) {
				done++
				break
			}
			if variant == "skip" {
				lost++
				break
			}
			if variant == "dead-letter" && attempt == maxTry {
				dead++
				em.Warnf("Message %d lỗi %d lần, chuyển sang dead letter queue để người xem", id, attempt)
				break
			}
			now += min(100<<min(attempt, 10), 10_000) // chờ lâu dần, tối đa 10 giây
		}
	}
	waiting := n - done - dead - lost
	em.Logf("Sau %.1f giây: xong %d, để riêng %d, bỏ mất %d, còn chờ %d. Tổng cộng %d lần thử", float64(now)/1000, done, dead, lost, waiting, tries)
	good := waiting == 0 && lost == 0
	summary := fmt.Sprintf("Đúng: xong %d, %d cái hỏng được để riêng chờ người xem.", done, dead)
	if waiting > 0 {
		summary = fmt.Sprintf("Sai: sau một giờ vẫn kẹt ở message %d, %d message lành phía sau phải chờ.", poison, waiting-1)
	} else if lost > 0 {
		summary = fmt.Sprintf("Sai: bỏ mất %d message, phần lớn chỉ cần thử lại là xong.", lost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "done", Label: "Xử lý xong", Value: float64(done), Unit: fmt.Sprintf("/ %d", n)},
		{Key: "waiting", Label: "Còn kẹt lại", Value: float64(waiting), Bad: waiting > 0},
		{Key: "lost", Label: "Bỏ mất", Value: float64(lost), Bad: lost > 0},
		{Key: "dead", Label: "Để riêng chờ người xem", Value: float64(dead)},
	}}, nil
}

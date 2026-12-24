// Package outbox: chủ đề 23. Ghi database và báo cho hệ thống khác, sao cho không mất và không báo nhầm.
package outbox

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "23", ID: "publish", Order: 1, Badge: "Cơ bản",
		Title:       "Có đơn hàng mà không ai giao",
		Description: "Lưu đơn vào Postgres rồi gửi sự kiện cho bên giao hàng. Server chết, hoặc đơn bị hủy phút chót. (Hàng đợi là bản thu nhỏ viết bằng Go)",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "orders", Label: "Số đơn", Default: 200, Min: 50, Max: 2000},
			{Key: "crash_every", Label: "Cứ mấy đơn thì server chết", Default: 20, Min: 5, Max: 40},
			{Key: "decline_every", Label: "Cứ mấy đơn thì bị từ chối lúc COMMIT", Default: 15, Min: 4, Max: 40},
		},
		Variants: []lab.Variant{
			{ID: "after-commit", Label: "COMMIT xong rồi gửi", Kind: "naive"},
			{ID: "before-commit", Label: "Gửi rồi mới COMMIT", Kind: "naive"},
			{ID: "outbox", Label: "Ghi sự kiện vào bảng outbox", Kind: "solution"},
		},
		Run: runPublish,
	}, lessonFS, "lesson/publish"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "23", ID: "relay", Order: 2, Badge: "Người chuyển thư",
		Title:       "Sự kiện nằm trong bảng mà không bao giờ được gửi",
		Description: "Tiến trình đọc bảng outbox rồi gửi đi. Đọc theo id lớn dần thì sót, đánh dấu sai lúc thì mất.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rounds", Label: "Số cặp đơn ghi cùng lúc", Default: 50, Min: 10, Max: 500},
			{Key: "crash_every", Label: "Cứ mấy lượt thì tiến trình gửi chết", Default: 10, Min: 3, Max: 10},
		},
		Variants: []lab.Variant{
			{ID: "last-id", Label: "Nhớ id cuối cùng đã gửi", Kind: "naive"},
			{ID: "mark-first", Label: "Đánh dấu đã gửi, rồi gửi", Kind: "naive"},
			{ID: "send-first", Label: "Khóa dòng, gửi, rồi đánh dấu", Kind: "solution"},
		},
		Run: runRelay,
	}, lessonFS, "lesson/relay"))
}

const schemaSQL = `
CREATE TABLE orders (id int PRIMARY KEY);
CREATE TABLE outbox (id bigserial PRIMARY KEY, order_id int NOT NULL, sent_at timestamptz);
CREATE INDEX ON outbox (id) WHERE sent_at IS NULL;`

var errDeclined = errors.New("vi phạm ràng buộc lúc commit")

// queue là hàng đợi thu nhỏ: chỉ cần nhớ mỗi đơn được báo mấy lần.
type queue map[int]int

func (q queue) publish(order int) { q[order]++ }

// report so hàng đợi với bảng orders: đơn nào không được báo, đơn nào được báo mà không tồn tại.
func report(ctx context.Context, pool *pgxpool.Pool, q queue, em *lab.Emitter) (lab.Result, error) {
	rows, err := pool.Query(ctx, `SELECT id FROM orders`)
	if err != nil {
		return lab.Result{}, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return lab.Result{}, err
	}
	real, lost, ghost, dup := map[int]bool{}, 0, 0, 0
	for _, id := range ids {
		real[id] = true
		if q[id] == 0 {
			lost++
		}
	}
	for id, n := range q {
		if !real[id] {
			ghost++
		}
		dup += n - 1
	}
	em.Logf("%d đơn trong database. %d đơn không được báo, %d sự kiện cho đơn không tồn tại, %d sự kiện gửi trùng", len(ids), lost, ghost, dup)
	good := lost == 0 && ghost == 0
	summary := fmt.Sprintf("Đúng: đơn nào cũng được báo. Có %d sự kiện trùng, bên nhận phải tự bỏ.", dup)
	if lost > 0 {
		summary = fmt.Sprintf("Sai: %d đơn đã lưu mà bên giao hàng không hề biết.", lost)
	} else if ghost > 0 {
		summary = fmt.Sprintf("Sai: bên giao hàng nhận %d đơn không hề tồn tại.", ghost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Đơn không được báo", Value: float64(lost), Bad: lost > 0},
		{Key: "ghost", Label: "Báo đơn không tồn tại", Value: float64(ghost), Bad: ghost > 0},
		{Key: "dup", Label: "Sự kiện gửi trùng", Value: float64(dup)},
	}}, nil
}

// ---------- bài 1 ----------

func runPublish(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "23", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		return lab.Result{}, err
	}
	q := queue{}
	for id := 1; id <= p["orders"]; id++ {
		crash := id%p["crash_every"] == 0
		decline := id%p["decline_every"] == 1 // lệch nhịp với crash
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `INSERT INTO orders VALUES ($1)`, id); err != nil {
				return err
			}
			switch variant {
			case "before-commit":
				q.publish(id) // gửi đi rồi thì không ROLLBACK được
			case "outbox":
				if _, err := tx.Exec(ctx, `INSERT INTO outbox (order_id) VALUES ($1)`, id); err != nil {
					return err
				}
			}
			if decline {
				return errDeclined
			}
			return nil
		})
		if errors.Is(err, errDeclined) {
			continue
		}
		if err != nil {
			return lab.Result{}, err
		}
		if variant == "after-commit" && !crash { // chết ngay sau COMMIT thì dòng dưới không bao giờ chạy
			q.publish(id)
		}
	}
	if variant == "outbox" {
		for n := 1; ; n++ {
			sent, err := sendFirst(ctx, pool, q, n%5 == 0) // tiến trình gửi cũng chết như ai
			if err != nil {
				return lab.Result{}, err
			}
			if sent == 0 {
				break
			}
		}
	}
	return report(ctx, pool, q, em)
}

// ---------- bài 2 ----------

var errCrash = errors.New("tiến trình gửi chết")

type event struct {
	ID    int64
	Order int
}

// pending lấy các sự kiện chưa gửi. SKIP LOCKED: nhiều tiến trình cùng chạy thì mỗi cái lấy phần khác nhau.
func pending(ctx context.Context, tx pgx.Tx) ([]event, error) {
	rows, err := tx.Query(ctx, `SELECT id, order_id FROM outbox WHERE sent_at IS NULL ORDER BY id LIMIT 10 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[event])
}

func mark(ctx context.Context, tx pgx.Tx, evs []event) error {
	ids := make([]int64, len(evs))
	for i, e := range evs {
		ids[i] = e.ID
	}
	_, err := tx.Exec(ctx, `UPDATE outbox SET sent_at = now() WHERE id = ANY($1)`, ids)
	return err
}

// sendFirst gửi rồi mới đánh dấu, tất cả trong một transaction. Chết ở giữa thì dấu bị rollback, lần sau gửi lại.
func sendFirst(ctx context.Context, pool *pgxpool.Pool, q queue, crash bool) (sent int, err error) {
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		evs, err := pending(ctx, tx)
		if err != nil || len(evs) == 0 {
			return err
		}
		for _, e := range evs {
			q.publish(e.Order)
		}
		sent = len(evs)
		if crash {
			return errCrash
		}
		return mark(ctx, tx, evs)
	})
	if errors.Is(err, errCrash) {
		err = nil
	}
	return sent, err
}

func markFirst(ctx context.Context, pool *pgxpool.Pool, q queue, crash bool) (int, error) {
	var evs []event
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) (err error) {
		if evs, err = pending(ctx, tx); err != nil || len(evs) == 0 {
			return err
		}
		return mark(ctx, tx, evs)
	})
	if err != nil || crash {
		return len(evs), err // đã đánh dấu mà chưa gửi: không ai gửi lại nữa
	}
	for _, e := range evs {
		q.publish(e.Order)
	}
	return len(evs), nil
}

func runRelay(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "23", 4, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		return lab.Result{}, err
	}
	q, turn, last := queue{}, 0, int64(0)
	relay := func() (int, error) {
		turn++
		crash := turn%p["crash_every"] == 0
		switch variant {
		case "mark-first":
			return markFirst(ctx, pool, q, crash)
		case "send-first":
			return sendFirst(ctx, pool, q, crash)
		}
		rows, err := pool.Query(ctx, `SELECT id, order_id FROM outbox WHERE id > $1 ORDER BY id`, last)
		if err != nil {
			return 0, err
		}
		evs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[event])
		for _, e := range evs {
			q.publish(e.Order)
			last = e.ID
		}
		return len(evs), err
	}
	const insert = `WITH o AS (INSERT INTO orders VALUES ($1)) INSERT INTO outbox (order_id) VALUES ($1)`
	for r := range p["rounds"] {
		// Đơn chậm lấy id trước nhưng COMMIT sau đơn nhanh. Tiến trình gửi chạy đúng vào khoảng giữa.
		slow, err := pool.Begin(ctx)
		if err != nil {
			return lab.Result{}, err
		}
		_, err = slow.Exec(ctx, insert, 2*r+1)
		if err == nil {
			_, err = pool.Exec(ctx, insert, 2*r+2)
		}
		if err == nil {
			_, err = relay()
		}
		if err != nil {
			_ = slow.Rollback(context.WithoutCancel(ctx))
			return lab.Result{}, err
		}
		if err := slow.Commit(ctx); err != nil {
			return lab.Result{}, err
		}
	}
	for { // chạy tiếp tới khi không còn gì để gửi
		n, err := relay()
		if err != nil {
			return lab.Result{}, err
		}
		if n == 0 {
			break
		}
	}
	return report(ctx, pool, q, em)
}

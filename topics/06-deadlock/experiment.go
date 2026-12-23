// Package deadlock: chủ đề 06. Hai transaction giữ khóa của nhau, và vì sao thứ tự khóa giải quyết được.
package deadlock

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "06", ID: "transfer", Order: 1, Badge: "Cơ bản",
		Title:       "Hai người chuyển tiền cho nhau cùng lúc",
		Description: "A chuyển cho B đúng lúc B chuyển cho A. Mỗi transaction khóa một dòng rồi chờ dòng kia.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rounds", Label: "Số cặp chuyển tiền ngược chiều", Help: "Mỗi deadlock mất khoảng 1 giây (deadlock_timeout) mới bị phát hiện", Default: 3, Min: 1, Max: 30},
			{Key: "hold_ms", Label: "Khoảng nghỉ giữa hai lần khóa (ms)", Default: 30, Min: 5, Max: 500},
		},
		Variants: []lab.Variant{
			{ID: "request-order", Label: "Khóa người gửi trước, người nhận sau", Kind: "naive"},
			{ID: "ordered", Label: "Luôn khóa id nhỏ trước", Kind: "solution"},
			{ID: "retry", Label: "Bắt lỗi 40P01 và chạy lại", Kind: "solution"},
		},
		Run: runTransfer,
	}, lessonFS, "lesson/transfer"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "06", ID: "bulk-upsert", Order: 2, Badge: "Deadlock ẩn",
		Title:       "Upsert hàng loạt theo thứ tự của map",
		Description: "Nhiều worker cùng cộng lượt xem cho một loạt trang. Key lấy từ map của Go nên thứ tự ngẫu nhiên.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "workers", Label: "Số worker", Default: 4, Min: 2, Max: 16},
			{Key: "keys", Label: "Số key mỗi batch", Default: 100, Min: 10, Max: 1000},
		},
		Variants: []lab.Variant{
			{ID: "map-order", Label: "Duyệt map rồi upsert từng key", Kind: "naive"},
			{ID: "sorted", Label: "Sắp xếp key trước", Kind: "solution"},
			{ID: "one-statement", Label: "Một câu INSERT đã sắp xếp", Kind: "solution"},
		},
		Run: runUpsert,
	}, lessonFS, "lesson/bulk-upsert"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// isDeadlock nhận ra lỗi 40P01 và trả chi tiết Postgres kèm theo (ai chờ ai).
func isDeadlock(err error) (*pgconn.PgError, bool) {
	var pe *pgconn.PgError
	return pe, errors.As(err, &pe) && pe.Code == "40P01"
}

// ---------- bài 1 ----------

func runTransfer(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "06", 4, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `
		CREATE TABLE accounts (id int PRIMARY KEY, balance int NOT NULL);
		INSERT INTO accounts VALUES (1, 1000), (2, 1000)`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, 2); err != nil {
		return lab.Result{}, err
	}

	hold := time.Duration(p["hold_ms"]) * time.Millisecond
	var deadlocks, retries, failed, done atomic.Int64

	move := func(ctx context.Context, name string, from, to, amount int) error {
		steps := []struct{ id, delta int }{{from, -amount}, {to, +amount}}
		if variant == "ordered" && steps[0].id > steps[1].id {
			steps[0], steps[1] = steps[1], steps[0]
		}
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			for i, s := range steps {
				if i > 0 {
					time.Sleep(hold) // logic nghiệp vụ giữa hai câu lệnh
				}
				if _, err := tx.Exec(ctx, `UPDATE accounts SET balance = balance + $2 WHERE id = $1`, s.id, s.delta); err != nil {
					return err
				}
			}
			return nil
		})
	}
	transfer := func(name string, from, to int) {
		for attempt := 0; ; attempt++ {
			err := move(ctx, name, from, to, 10)
			if err == nil {
				done.Add(1)
				return
			}
			pe, dead := isDeadlock(err)
			if dead && deadlocks.Add(1) == 1 {
				em.Warnf("%s bị Postgres hủy: %s\n%s", name, pe.Message, pe.Detail)
			}
			if !dead || variant != "retry" || attempt == 5 {
				failed.Add(1)
				return
			}
			retries.Add(1)
			time.Sleep(time.Duration(rand.IntN(20)) * time.Millisecond) // lệch nhịp để không đụng lại
		}
	}

	start := time.Now()
	for range p["rounds"] {
		var wg sync.WaitGroup
		wg.Go(func() { transfer("Giao dịch 1→2", 1, 2) })
		wg.Go(func() { transfer("Giao dịch 2→1", 2, 1) })
		wg.Wait()
	}
	elapsed := time.Since(start)
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	var total int
	if err := pool.QueryRow(ctx, `SELECT sum(balance) FROM accounts`).Scan(&total); err != nil {
		return lab.Result{}, err
	}
	em.Logf("%d giao dịch thành công, %d thất bại, tổng tiền %d", done.Load(), failed.Load(), total)

	ok := failed.Load() == 0 && total == 2000
	summary := "Đúng: mọi giao dịch đều thành công."
	if !ok {
		summary = fmt.Sprintf("Sai: %d/%d giao dịch thất bại vì deadlock.", failed.Load(), 2*p["rounds"])
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "done", Label: "Giao dịch thành công", Value: float64(done.Load())},
		{Key: "failed", Label: "Giao dịch thất bại", Value: float64(failed.Load()), Bad: failed.Load() > 0},
		{Key: "deadlocks", Label: "Số lần deadlock", Value: float64(deadlocks.Load()), Bad: deadlocks.Load() > 0},
		{Key: "retries", Label: "Số lần chạy lại", Value: float64(retries.Load())},
		{Key: "per_round", Label: "Thời gian mỗi cặp", Value: ms(elapsed) / float64(p["rounds"]), Unit: "ms"},
	}}, nil
}

// ---------- bài 2 ----------

const upsertOne = `INSERT INTO views (page, n) VALUES ($1, 1) ON CONFLICT (page) DO UPDATE SET n = views.n + 1`

func runUpsert(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers := p["workers"]
	pool, cleanup, err := labdb.Sandbox(ctx, "06", int32(workers), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `CREATE TABLE views (page text PRIMARY KEY, n int NOT NULL)`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, workers); err != nil {
		return lab.Result{}, err
	}

	batch := map[string]int{}
	for i := range p["keys"] {
		batch[fmt.Sprintf("/bai-viet/%04d", i)] = 1
	}
	// Đợi mọi worker có connection và bắt đầu cùng lúc.
	ready := make(chan struct{})
	var began sync.WaitGroup
	began.Add(workers)

	var deadlocks, failed atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for w := range workers {
		wg.Go(func() {
			err := flush(ctx, pool, variant, batch, func() { began.Done(); <-ready })
			if err == nil {
				return
			}
			failed.Add(1)
			if pe, dead := isDeadlock(err); dead {
				if deadlocks.Add(1) == 1 {
					em.Warnf("worker %d mất cả batch: %s\n%s", w, pe.Message, pe.Detail)
				}
				return
			}
			em.Warnf("worker %d lỗi: %v", w, err)
		})
	}
	began.Wait()
	close(ready)
	wg.Wait()
	elapsed := time.Since(start)
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	var total int
	if err := pool.QueryRow(ctx, `SELECT coalesce(sum(n), 0) FROM views`).Scan(&total); err != nil {
		return lab.Result{}, err
	}
	want := workers * p["keys"]
	em.Logf("Tổng lượt xem ghi được: %d, đúng là %d", total, want)
	ok := failed.Load() == 0 && total == want
	summary := "Đúng: không batch nào bị hủy."
	if !ok {
		summary = fmt.Sprintf("Sai: %d/%d batch bị hủy, mất %d lượt xem.", failed.Load(), workers, want-total)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "failed", Label: "Batch bị hủy", Value: float64(failed.Load()), Bad: !ok},
		{Key: "deadlocks", Label: "Số lần deadlock", Value: float64(deadlocks.Load()), Bad: deadlocks.Load() > 0},
		{Key: "lost", Label: "Lượt xem bị mất", Value: float64(want - total), Bad: total != want},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

// flush ghi một batch trong một transaction. begin được gọi khi transaction đã mở.
func flush(ctx context.Context, pool *pgxpool.Pool, variant string, batch map[string]int, begin func()) error {
	keys := make([]string, 0, len(batch))
	for k := range batch { // Go cố ý duyệt map theo thứ tự ngẫu nhiên
		keys = append(keys, k)
	}
	if variant != "map-order" {
		slices.Sort(keys)
	}
	tx, err := pool.Begin(ctx)
	begin() // gọi cả khi Begin lỗi để các worker khác không chờ mãi
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background()) // không làm gì nếu đã commit

	if variant == "one-statement" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO views (page, n)
			SELECT page, 1 FROM unnest($1::text[]) AS page ORDER BY page
			ON CONFLICT (page) DO UPDATE SET n = views.n + 1`, keys); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	for _, k := range keys {
		if _, err := tx.Exec(ctx, upsertOne, k); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// Package hotrow: chủ đề 08. Mọi request cùng sửa một dòng thì phải xếp hàng, và cách chia nhỏ điểm nóng.
package hotrow

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "08", ID: "like-counter", Order: 1, Badge: "Cơ bản",
		Title:       "Bài viết viral và bộ đếm like",
		Description: "Nhiều người cùng bấm like một bài. Mỗi lượt like cộng 1 vào cùng một dòng.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "workers", Label: "Số người bấm cùng lúc", Default: 20, Min: 2, Max: 50},
			{Key: "likes", Label: "Tổng số like", Default: 300, Min: 50, Max: 5000},
			{Key: "hold_ms", Label: "Phần còn lại của transaction (ms)", Help: "Việc làm sau khi cộng, trước khi commit", Default: 5, Min: 2, Max: 100},
			{Key: "slots", Label: "Số ngăn khi chia nhỏ", Default: 16, Min: 1, Max: 128},
		},
		Variants: []lab.Variant{
			{ID: "single-row", Label: "Cộng thẳng vào một dòng", Kind: "naive"},
			{ID: "sharded", Label: "Chia bộ đếm thành nhiều dòng", Kind: "solution"},
			{ID: "batching", Label: "Gom trong RAM, ghi định kỳ", Kind: "solution"},
		},
		Run: runLikes,
	}, lessonFS, "lesson/like-counter"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "08", ID: "lock-late", Order: 2, Badge: "Sửa một dòng code",
		Title:       "Khóa dòng nóng sớm hay muộn",
		Description: "Đặt hàng gồm nhiều bước, trong đó một bước cộng doanh thu của shop. Đặt bước đó ở đầu hay cuối?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "workers", Label: "Số người đặt cùng lúc", Default: 20, Min: 2, Max: 50},
			{Key: "orders", Label: "Tổng số đơn", Default: 100, Min: 20, Max: 2000},
			{Key: "step_ms", Label: "Mỗi bước mất (ms)", Default: 5, Min: 2, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "hot-first", Label: "Cộng doanh thu trước", Kind: "naive"},
			{ID: "hot-last", Label: "Cộng doanh thu sau cùng", Kind: "solution"},
		},
		Run: runLockLate,
	}, lessonFS, "lesson/lock-late"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// parallel chia n việc cho workers goroutine, dừng ở lỗi đầu tiên.
func parallel(ctx context.Context, workers, n int, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for ctx.Err() == nil && next.Add(1) <= int64(n) {
				if err := fn(ctx); err != nil {
					cancel(err)
				}
			}
		})
	}
	wg.Wait()
	return context.Cause(ctx)
}

// ---------- bài 1 ----------

func runLikes(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers, likes, slots := p["workers"], p["likes"], p["slots"]
	hold := time.Duration(p["hold_ms"]) * time.Millisecond
	pool, cleanup, err := labdb.Sandbox(ctx, "08", int32(workers+2), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE likes (id bigserial PRIMARY KEY, post_id int NOT NULL);
		CREATE TABLE counters (post_id int, slot int, n int NOT NULL, PRIMARY KEY (post_id, slot));
		INSERT INTO counters SELECT 1, i, 0 FROM generate_series(0, %d) i`, slots-1)); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, workers+2); err != nil {
		return lab.Result{}, err
	}

	const inc = `UPDATE counters SET n = n + $2 WHERE post_id = 1 AND slot = $1`
	var pending, updates atomic.Int64
	flush := func(ctx context.Context) error {
		n := pending.Swap(0)
		if n == 0 {
			return nil
		}
		updates.Add(1)
		if _, err := pool.Exec(ctx, inc, 0, n); err != nil {
			pending.Add(n) // chưa ghi được thì giữ lại cho lần sau
			return err
		}
		return nil
	}
	flushErr := make(chan error, 1)
	stop := make(chan struct{})
	if variant == "batching" {
		go func() {
			t := time.NewTicker(50 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-t.C:
					_ = flush(ctx) // lỗi thì lần sau ghi bù
				case <-stop:
					flushErr <- flush(ctx) // ghi nốt trước khi tắt
					return
				}
			}
		}()
	}

	serial := time.Duration(likes) * hold
	em.Logf("%d like, mỗi transaction giữ %d ms: nếu phải xếp hàng thì mất ít nhất %.0f ms", likes, p["hold_ms"], ms(serial))
	start := time.Now()
	err = parallel(ctx, workers, likes, func(ctx context.Context) error {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `INSERT INTO likes (post_id) VALUES (1)`); err != nil {
				return err
			}
			if variant != "batching" {
				slot := 0
				if variant == "sharded" {
					slot = rand.IntN(slots)
				}
				updates.Add(1)
				if _, err := tx.Exec(ctx, inc, slot, 1); err != nil {
					return err
				}
			}
			time.Sleep(hold) // ghi thông báo, cập nhật bảng khác...
			return nil
		})
		if err == nil && variant == "batching" {
			pending.Add(1) // chỉ đếm sau khi like đã commit
		}
		return err
	})
	elapsed := time.Since(start)
	close(stop)
	if variant == "batching" {
		err = errors.Join(err, <-flushErr)
	}
	if err != nil {
		return lab.Result{}, err
	}

	var total int
	if err := pool.QueryRow(ctx, `SELECT sum(n) FROM counters WHERE post_id = 1`).Scan(&total); err != nil {
		return lab.Result{}, err
	}
	em.Logf("Xong sau %.0f ms, bộ đếm = %d, số lần UPDATE bộ đếm = %d", ms(elapsed), total, updates.Load())
	return verdict(elapsed, serial, likes, total, "like/s", lab.Metric{
		Key: "updates", Label: "Lần UPDATE bộ đếm", Value: float64(updates.Load())}), nil
}

// verdict: đếm phải đúng, và phải nhanh hơn hẳn so với xếp hàng từng người một.
func verdict(elapsed, serial time.Duration, want, got int, unit string, extra ...lab.Metric) lab.Result {
	queued := elapsed > serial/2
	summary := fmt.Sprintf("Đúng: chạy song song được, nhanh gấp %.0f lần xếp hàng.", serial.Seconds()/elapsed.Seconds())
	switch {
	case got != want:
		summary = fmt.Sprintf("Sai: đếm được %d, đúng ra là %d.", got, want)
	case queued:
		summary = "Đếm đúng, nhưng mọi người phải xếp hàng từng người một."
	}
	return lab.Result{OK: got == want && !queued, Summary: summary, Metrics: append([]lab.Metric{
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms", Bad: queued},
		{Key: "ops", Label: "Thông lượng", Value: float64(want) / elapsed.Seconds(), Unit: unit},
		{Key: "total", Label: "Bộ đếm cuối cùng", Value: float64(got), Bad: got != want},
	}, extra...)}
}

// ---------- bài 2 ----------

func runLockLate(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers, orders := p["workers"], p["orders"]
	step := time.Duration(p["step_ms"]) * time.Millisecond
	const steps = 3
	pool, cleanup, err := labdb.Sandbox(ctx, "08", int32(workers), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `
		CREATE TABLE shops (id int PRIMARY KEY, orders int NOT NULL);
		CREATE TABLE order_items (id bigserial PRIMARY KEY, step int NOT NULL);
		INSERT INTO shops VALUES (1, 0)`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, workers); err != nil {
		return lab.Result{}, err
	}
	hot := func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE shops SET orders = orders + 1 WHERE id = 1`)
		return err
	}
	serial := time.Duration(orders*steps) * step
	em.Logf("%d đơn, mỗi đơn %d bước × %d ms", orders, steps, p["step_ms"])
	start := time.Now()
	err = parallel(ctx, workers, orders, func(ctx context.Context) error { return placeOrder(ctx, pool, variant, steps, step, hot) })
	elapsed := time.Since(start)
	if err != nil {
		return lab.Result{}, err
	}
	var total int
	if err := pool.QueryRow(ctx, `SELECT orders FROM shops WHERE id = 1`).Scan(&total); err != nil {
		return lab.Result{}, err
	}
	em.Logf("Xong sau %.0f ms, shop ghi nhận %d đơn", ms(elapsed), total)
	return verdict(elapsed, serial, orders, total, "đơn/s"), nil
}

func placeOrder(ctx context.Context, pool *pgxpool.Pool, variant string, steps int, step time.Duration, hot func(context.Context, pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if variant == "hot-first" {
			if err := hot(ctx, tx); err != nil {
				return err
			}
		}
		for i := range steps {
			if _, err := tx.Exec(ctx, `INSERT INTO order_items (step) VALUES ($1)`, i); err != nil {
				return err
			}
			time.Sleep(step)
		}
		if variant == "hot-last" {
			return hot(ctx, tx)
		}
		return nil
	})
}

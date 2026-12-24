// Package migration: chủ đề 10. Đổi schema trên bảng đang có người dùng mà không làm đứng ứng dụng.
package migration

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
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
		Topic: "10", ID: "lock-queue", Order: 1, Badge: "Thêm cột",
		Title:       "Thêm một cột làm đứng cả trang web",
		Description: "ALTER TABLE thêm cột chỉ mất vài ms. Nhưng đúng lúc đó có một báo cáo đang đọc bảng.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "report_ms", Label: "Báo cáo chạy trong (ms)", Default: 1500, Min: 800, Max: 10000},
			{Key: "lock_timeout_ms", Label: "lock_timeout (ms)", Default: 50, Min: 5, Max: 300},
		},
		Variants: []lab.Variant{
			{ID: "plain-alter", Label: "ALTER TABLE thẳng", Kind: "naive"},
			{ID: "lock-timeout", Label: "lock_timeout + thử lại", Kind: "solution"},
		},
		Run: runLockQueue,
	}, lessonFS, "lesson/lock-queue"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "10", ID: "create-index", Order: 2, Badge: "Tạo index",
		Title:       "Tạo index trên bảng đang được ghi",
		Description: "Ứng dụng ghi liên tục vào bảng trong lúc index được tạo.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số dòng", Default: 1000000, Min: 100000, Max: 5000000},
		},
		Variants: []lab.Variant{
			{ID: "plain", Label: "CREATE INDEX", Kind: "naive"},
			{ID: "concurrently", Label: "CREATE INDEX CONCURRENTLY", Kind: "solution"},
		},
		Run: runCreateIndex,
	}, lessonFS, "lesson/create-index"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "10", ID: "change-type", Order: 3, Badge: "Đổi kiểu cột",
		Title:       "Cột int sắp tràn, phải đổi sang bigint",
		Description: "Đổi kiểu cột phải viết lại từng dòng. Bảng lớn thì mất bao lâu, và ứng dụng làm gì trong lúc đó?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số dòng", Default: 500000, Min: 100000, Max: 2000000},
			{Key: "batch", Label: "Mỗi đợt chép (dòng)", Default: 5000, Min: 500, Max: 50000},
		},
		Variants: []lab.Variant{
			{ID: "alter-type", Label: "ALTER COLUMN TYPE", Kind: "naive"},
			{ID: "expand-contract", Label: "Cột mới, chép dần, rồi đổi tên", Kind: "solution"},
		},
		Run: runChangeType,
	}, lessonFS, "lesson/change-type"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- tải nền giả lập ứng dụng ----------

// traffic là nhiều goroutine gọi op liên tục và ghi lại lần chờ lâu nhất.
type traffic struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex
	worst  time.Duration
	ops    int
	replan int // số lần gặp lỗi "cached plan must not change result type"
	err    error
}

// isStalePlan nhận ra lỗi "cached plan must not change result type": cột đổi kiểu, statement đã chuẩn bị
// trên connection đó không dùng được nữa. pgx bỏ nó khỏi cache nên lần gọi sau trên connection đó sẽ được.
func isStalePlan(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "0A000"
}

func startTraffic(ctx context.Context, workers int, op func(ctx context.Context) error) *traffic {
	ctx, cancel := context.WithCancel(ctx)
	t := &traffic{cancel: cancel}
	for range workers {
		t.wg.Go(func() {
			for ctx.Err() == nil {
				start := time.Now()
				err := op(ctx)
				replan := 0
				// Mỗi connection có cache statement riêng, nên gọi lại có thể trúng một connection khác cũng còn bản cũ.
				for ; isStalePlan(err) && replan < appWorkers+4; replan++ {
					err = op(ctx)
				}
				d := time.Since(start)
				t.mu.Lock()
				if ctx.Err() == nil {
					t.worst = max(t.worst, d)
					t.ops++
					t.replan += replan
					if err != nil && t.err == nil {
						t.err = err
					}
				}
				t.mu.Unlock()
				time.Sleep(time.Millisecond)
			}
		})
	}
	return t
}

// reset quên số đo của giai đoạn khởi động.
func (t *traffic) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.worst, t.ops, t.replan = 0, 0, 0
}

func (t *traffic) stop() error {
	t.cancel()
	t.wg.Wait()
	return t.err
}

// during chạy migrate trong lúc ứng dụng đang có tải, rồi so lần đứng lâu nhất với thời gian migration.
func during(t *traffic, em *lab.Emitter, migrate func() error) (lab.Result, error) {
	time.Sleep(100 * time.Millisecond) // cho tải ổn định
	t.reset()
	start := time.Now()
	err := migrate()
	took := time.Since(start)
	time.Sleep(20 * time.Millisecond) // để các request bị kẹt kịp ghi số đo
	if err := errors.Join(err, t.stop()); err != nil {
		return lab.Result{}, err
	}

	bad := t.worst > took/2
	em.Logf("Migration mất %.0f ms, request chờ lâu nhất %.0f ms, ứng dụng làm được %d request", ms(took), ms(t.worst), t.ops)
	summary := fmt.Sprintf("Đúng: migration chạy %.0f ms mà ứng dụng chỉ khựng nhiều nhất %.0f ms.", ms(took), ms(t.worst))
	if bad {
		summary = fmt.Sprintf("Sai: ứng dụng đứng hình %.0f ms trong lúc migration chạy.", ms(t.worst))
	}
	return lab.Result{OK: !bad, Summary: summary, Metrics: []lab.Metric{
		{Key: "worst", Label: "Request chờ lâu nhất", Value: ms(t.worst), Unit: "ms", Bad: bad},
		{Key: "took", Label: "Migration chạy trong", Value: ms(took), Unit: "ms"},
		{Key: "ops", Label: "Request làm được trong lúc đó", Value: float64(t.ops)},
	}}, nil
}

const appWorkers = 8

// open dựng bảng rồi đẩy hết dữ liệu xuống đĩa trước khi đo, để checkpoint và autovacuum không chen vào số liệu.
func open(ctx context.Context, setup, table string) (*pgxpool.Pool, func(), error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "10", appWorkers+4, nil)
	if err != nil {
		return nil, nil, err
	}
	if _, err = pool.Exec(ctx, setup); err == nil {
		_, err = pool.Exec(ctx, `VACUUM ANALYZE `+table)
	}
	if err == nil {
		_, _ = pool.Exec(ctx, `CHECKPOINT`) // không có quyền thì thôi, chỉ làm số đo nhiễu hơn
		err = labdb.Warm(ctx, pool, appWorkers+4)
	}
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return pool, cleanup, nil
}

// lockedDDL chạy các câu DDL trong một transaction có lock_timeout, không lấy được khóa thì nghỉ rồi thử lại.
func lockedDDL(ctx context.Context, pool *pgxpool.Pool, timeout time.Duration, em *lab.Emitter, ddl string) error {
	for attempt := 1; ; attempt++ {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, fmt.Sprintf(`SET LOCAL lock_timeout = '%dms'; %s`, timeout.Milliseconds(), ddl))
			return err
		})
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "55P03" { // lock_not_available
			if err == nil {
				em.Logf("DDL xong ở lần thử thứ %d", attempt)
			}
			return err
		}
		em.Logf("Lần %d: không lấy được khóa trong %d ms, rút lui cho ứng dụng chạy", attempt, timeout.Milliseconds())
		select {
		case <-time.After(4 * timeout):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// ---------- bài 1 ----------

func runLockQueue(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx, `
		CREATE TABLE users (id int PRIMARY KEY, name text NOT NULL);
		INSERT INTO users SELECT i, 'user ' || i FROM generate_series(1, 1000) i`, "users")
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()

	app := startTraffic(ctx, appWorkers, func(ctx context.Context) error {
		var name string
		return pool.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, 1+rand.IntN(1000)).Scan(&name)
	})
	started := make(chan struct{})
	report := make(chan error, 1)
	go func() {
		report <- pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var n int
			err := tx.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
			close(started)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `SELECT pg_sleep($1)`, float64(p["report_ms"])/1000)
			return err
		})
	}()
	<-started
	em.Logf("Một báo cáo đang đọc bảng users, sẽ xong sau %d ms", p["report_ms"])

	const ddl = `ALTER TABLE users ADD COLUMN phone text`
	res, err := during(app, em, func() error {
		if variant == "plain-alter" {
			_, err := pool.Exec(ctx, ddl)
			return err
		}
		return lockedDDL(ctx, pool, time.Duration(p["lock_timeout_ms"])*time.Millisecond, em, ddl)
	})
	return res, errors.Join(err, <-report)
}

// ---------- bài 2 ----------

func runCreateIndex(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx, fmt.Sprintf(`
		CREATE TABLE orders (id bigserial PRIMARY KEY, email text NOT NULL);
		INSERT INTO orders (email) SELECT 'khach' || (i::bigint * 7919 %% %[1]d) || '@example.com' FROM generate_series(1, %[1]d) i`, p["rows"]), "orders")
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	em.Logf("Bảng %d dòng, ứng dụng INSERT liên tục", p["rows"])

	app := startTraffic(ctx, appWorkers, func(ctx context.Context) error {
		_, err := pool.Exec(ctx, `INSERT INTO orders (email) VALUES ('moi@example.com')`)
		return err
	})
	ddl := `CREATE INDEX orders_email ON orders (email)`
	if variant == "concurrently" {
		ddl = `CREATE INDEX CONCURRENTLY orders_email ON orders (email)`
	}
	res, err := during(app, em, func() error { _, err := pool.Exec(ctx, ddl); return err })
	if err != nil {
		return res, err
	}
	var valid bool
	if err := pool.QueryRow(ctx, `SELECT indisvalid FROM pg_index WHERE indexrelid = 'orders_email'::regclass`).Scan(&valid); err != nil {
		return res, err
	}
	em.Logf("indisvalid = %v", valid)
	res.OK = res.OK && valid
	return res, nil
}

// ---------- bài 3 ----------

func runChangeType(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	rows := p["rows"]
	pool, cleanup, err := open(ctx, fmt.Sprintf(`
		CREATE TABLE views (id int PRIMARY KEY, n int NOT NULL);
		INSERT INTO views SELECT i, 0 FROM generate_series(1, %d) i`, rows), "views")
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()

	var mu sync.Mutex
	var bumped int64
	app := startTraffic(ctx, appWorkers, func(ctx context.Context) error {
		id := 1 + rand.IntN(rows)
		// Không hủy giữa chừng, để biết chắc lần cộng này đã được ghi.
		if _, err := pool.Exec(context.WithoutCancel(ctx), `UPDATE views SET n = n + 1 WHERE id = $1`, id); err != nil {
			return err
		}
		mu.Lock()
		bumped++
		mu.Unlock()
		var n int64
		return pool.QueryRow(ctx, `SELECT n FROM views WHERE id = $1`, id).Scan(&n)
	})
	res, err := during(app, em, func() error {
		if variant == "alter-type" {
			_, err := pool.Exec(ctx, `ALTER TABLE views ALTER COLUMN n TYPE bigint`)
			return err
		}
		return expandContract(ctx, pool, rows, p["batch"], em)
	})
	if err != nil {
		return res, err
	}

	var kind string
	var sum int64
	if err := pool.QueryRow(ctx, `SELECT pg_typeof(max(n))::text, sum(n)::bigint FROM views`).Scan(&kind, &sum); err != nil {
		return res, err
	}
	lost := bumped - sum
	em.Logf("Kiểu cột giờ là %s. Ứng dụng đã cộng %d lần, bảng ghi nhận %d. Số lần query lỗi vì statement cũ: %d", kind, bumped, sum, app.replan)
	if lost != 0 {
		res.OK, res.Summary = false, fmt.Sprintf("Sai: mất %d lần ghi trong lúc chuyển cột.", lost)
	}
	res.OK = res.OK && kind == "bigint"
	res.Metrics = append(res.Metrics, lab.Metric{Key: "lost", Label: "Lần ghi bị mất", Value: float64(lost), Bad: lost != 0})
	return res, nil
}

func expandContract(ctx context.Context, pool *pgxpool.Pool, rows, batch int, em *lab.Emitter) error {
	const lockTimeout = 100 * time.Millisecond
	// 1. Mở rộng: thêm cột mới, trigger giữ cho mọi lần ghi từ giờ có ở cả hai cột.
	if err := lockedDDL(ctx, pool, lockTimeout, em, `
		ALTER TABLE views ADD COLUMN n_new bigint;
		CREATE FUNCTION sync_n() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN NEW.n_new := NEW.n; RETURN NEW; END';
		CREATE TRIGGER sync_n BEFORE INSERT OR UPDATE ON views FOR EACH ROW EXECUTE FUNCTION sync_n()`); err != nil {
		return err
	}
	// 2. Chép dữ liệu cũ, mỗi đợt một transaction ngắn.
	for from := 1; from <= rows; from += batch {
		if _, err := pool.Exec(ctx, `
			UPDATE views SET n_new = n WHERE id BETWEEN $1 AND $2 AND n_new IS NULL`, from, from+batch-1); err != nil {
			return err
		}
	}
	em.Logf("Đã chép %d dòng, mỗi đợt %d", rows, batch)
	// 3. NOT NULL không cần khóa lâu: CHECK NOT VALID, rồi VALIDATE (chỉ khóa nhẹ), SET NOT NULL dùng lại CHECK đó.
	if err := lockedDDL(ctx, pool, lockTimeout, em, `
		ALTER TABLE views ADD CONSTRAINT n_new_nn CHECK (n_new IS NOT NULL) NOT VALID`); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE views VALIDATE CONSTRAINT n_new_nn`); err != nil {
		return err
	}
	// 4. Đổi tên trong một transaction: ứng dụng chỉ thấy cột n đổi kiểu trong chớp mắt.
	return lockedDDL(ctx, pool, lockTimeout, em, `
		ALTER TABLE views ALTER COLUMN n_new SET NOT NULL;
		ALTER TABLE views DROP CONSTRAINT n_new_nn;
		DROP TRIGGER sync_n ON views;
		ALTER TABLE views DROP COLUMN n;
		ALTER TABLE views RENAME COLUMN n_new TO n`)
}

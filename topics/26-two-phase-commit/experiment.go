// Package twophase: chủ đề 26. Commit trên hai database cùng lúc bằng two-phase commit, và cái giá khi người điều phối chết.
package twophase

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	// Postgres mặc định tắt PREPARE TRANSACTION. docker-compose.yml của repo có bật.
	lab.RegisterProbe("postgres-2pc", func(ctx context.Context) error {
		pool, err := labdb.Open(ctx, 1)
		if err != nil {
			return err
		}
		defer pool.Close()
		var n int
		if err := pool.QueryRow(ctx, `SELECT current_setting('max_prepared_transactions')::int`).Scan(&n); err != nil {
			return err
		}
		if n < 10 {
			return fmt.Errorf("max_prepared_transactions = %d, cần ít nhất 10", n)
		}
		return nil
	})

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "26", ID: "atomic", Order: 1, Badge: "Cơ bản",
		Title:       "Chuyển tiền giữa hai ngân hàng",
		Description: "Tiền trừ ở database A, cộng ở database B. Người điều phối chết giữa hai lần COMMIT.",
		Needs:       []string{"postgres", "postgres-2pc"},
		Params: []lab.Param{
			{Key: "transfers", Label: "Số lần chuyển", Default: 60, Min: 20, Max: 500},
			{Key: "crash_every", Label: "Cứ mấy lần thì chết một lần", Default: 10, Min: 8, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "two-commits", Label: "COMMIT lần lượt", Kind: "naive"},
			{ID: "2pc-guess", Label: "2PC, dọn dẹp bằng cách đoán", Kind: "naive"},
			{ID: "2pc", Label: "2PC, ghi lại quyết định", Kind: "solution"},
		},
		Run: runAtomic,
	}, lessonFS, "lesson/atomic"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "26", ID: "in-doubt", Order: 2, Badge: "Vì sao ít dùng",
		Title:       "Người điều phối chết, cả tài khoản bị treo",
		Description: "Hai bên đã hứa sẽ commit và đang chờ lệnh. Người ra lệnh không còn đó. Những người khác cần tài khoản này thì sao?",
		Needs:       []string{"postgres", "postgres-2pc"},
		Params: []lab.Param{
			{Key: "down_ms", Label: "Người điều phối chết trong (ms)", Default: 1000, Min: 300, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "2pc", Label: "Two-phase commit", Kind: "naive"},
			{ID: "outbox", Label: "Transaction riêng + việc cần làm nốt", Kind: "solution"},
		},
		Run: runInDoubt,
	}, lessonFS, "lesson/in-doubt"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

const gidPrefix = "lab26-"

// Hai schema đóng vai hai database độc lập: mỗi bên một connection và một transaction riêng.
const schemaSQL = `
CREATE TABLE a_accounts (id int PRIMARY KEY, balance int NOT NULL);
CREATE TABLE b_accounts (id int PRIMARY KEY, balance int NOT NULL);
CREATE TABLE decisions (gid text PRIMARY KEY);              -- nhật ký của người điều phối
CREATE TABLE a_outbox (id int PRIMARY KEY, amount int NOT NULL);
CREATE TABLE b_inbox (id int PRIMARY KEY);
INSERT INTO a_accounts SELECT i, 100 FROM generate_series(1, 500) i;
INSERT INTO b_accounts SELECT i, 0 FROM generate_series(1, 500) i;`

// prepared liệt kê các transaction đang treo do bài này tạo ra.
func prepared(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	rows, err := pool.Query(ctx, `SELECT gid FROM pg_prepared_xacts WHERE database = current_database() AND starts_with(gid, $1) ORDER BY prepared`, gidPrefix)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// open dựng sandbox. Transaction đã PREPARE sống qua cả khi đóng connection và giữ khóa bảng,
// nên phải dọn trước khi xóa schema, nếu không DROP SCHEMA sẽ chờ mãi.
func open(ctx context.Context) (*pgxpool.Pool, func(), error) {
	admin, err := labdb.Open(ctx, 1)
	if err != nil {
		return nil, nil, err
	}
	sweep := func(ctx context.Context) error {
		gids, err := prepared(ctx, admin)
		for _, g := range gids {
			_, e := admin.Exec(ctx, fmt.Sprintf(`ROLLBACK PREPARED '%s'`, g))
			err = errors.Join(err, e)
		}
		return err
	}
	if err := sweep(ctx); err != nil { // còn sót từ lần chạy bị ngắt ngang
		admin.Close()
		return nil, nil, err
	}
	pool, drop, err := labdb.Sandbox(ctx, "26", 5, nil)
	if err != nil {
		admin.Close()
		return nil, nil, err
	}
	cleanup := func() {
		c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = sweep(c)
		admin.Close()
		drop()
	}
	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		cleanup()
		return nil, nil, err
	}
	return pool, cleanup, nil
}

const (
	debitA  = `UPDATE a_accounts SET balance = balance - 100 WHERE id = $1`
	creditB = `UPDATE b_accounts SET balance = balance + 100 WHERE id = $1`
)

// prepare chạy một câu lệnh trong transaction rồi PREPARE: từ đây database hứa sẽ commit được, dù có khởi động lại.
func prepare(ctx context.Context, pool *pgxpool.Pool, gid, sql string, id int) error {
	c, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer c.Release()
	if _, err := c.Exec(ctx, `BEGIN`); err != nil {
		return err
	}
	if _, err := c.Exec(ctx, sql, id); err != nil {
		_, e := c.Exec(ctx, `ROLLBACK`)
		return errors.Join(err, e)
	}
	_, err = c.Exec(ctx, fmt.Sprintf(`PREPARE TRANSACTION '%s'`, gid))
	return err
}

func finish(ctx context.Context, pool *pgxpool.Pool, verb, gid string) error {
	_, err := pool.Exec(ctx, fmt.Sprintf(`%s PREPARED '%s'`, verb, gid))
	return err
}

func names(id int) (tx, a, b string) {
	tx = fmt.Sprintf("%s%d", gidPrefix, id)
	return tx, tx + "-a", tx + "-b"
}

// ---------- bài 1 ----------

var errCrash = errors.New("người điều phối chết")

func twoCommits(ctx context.Context, pool *pgxpool.Pool, id int, crash bool) error {
	if _, err := pool.Exec(ctx, debitA, id); err != nil { // COMMIT ở A
		return err
	}
	if crash {
		return errCrash
	}
	_, err := pool.Exec(ctx, creditB, id) // COMMIT ở B
	return err
}

// twoPhase: crash = 1 là chết trước khi quyết định, 2 là chết khi A đã commit còn B thì chưa.
func twoPhase(ctx context.Context, pool *pgxpool.Pool, id, crash int) error {
	tx, a, b := names(id)
	// Pha 1: hỏi từng bên có commit được không.
	if err := prepare(ctx, pool, a, debitA, id); err != nil {
		return err
	}
	if err := prepare(ctx, pool, b, creditB, id); err != nil {
		return errors.Join(err, finish(ctx, pool, "ROLLBACK", a))
	}
	if crash == 1 {
		return errCrash
	}
	// Ghi quyết định. Dòng này commit xong là giao dịch chắc chắn thành công, dù sau đó ai chết.
	if _, err := pool.Exec(ctx, `INSERT INTO decisions VALUES ($1)`, tx); err != nil {
		return err
	}
	// Pha 2: ra lệnh.
	if err := finish(ctx, pool, "COMMIT", a); err != nil {
		return err
	}
	if crash == 2 {
		return errCrash
	}
	return finish(ctx, pool, "COMMIT", b)
}

func runAtomic(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	crashes := 0
	for id := 1; id <= p["transfers"]; id++ {
		crash := 0
		if id%p["crash_every"] == 0 {
			crashes++
			crash = 1 + crashes%2 // luân phiên hai thời điểm chết
			if crashes > 6 {      // mỗi lần chết để lại transaction treo, mà Postgres chỉ cho một số có hạn
				crash = 0
				crashes--
			}
		}
		if variant == "two-commits" {
			err = twoCommits(ctx, pool, id, crash > 0)
		} else {
			err = twoPhase(ctx, pool, id, crash)
		}
		if err != nil && !errors.Is(err, errCrash) {
			return lab.Result{}, err
		}
	}

	// Khôi phục: xử lý những transaction còn treo.
	gids, err := prepared(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	if variant != "two-commits" {
		em.Logf("%d lần chết, để lại %d transaction treo trong pg_prepared_xacts", crashes, len(gids))
	}
	committed, rolledBack := 0, 0
	for _, g := range gids {
		verb := "ROLLBACK" // không thấy quyết định: chưa ai commit, hủy là an toàn
		if variant == "2pc" {
			var decided bool
			if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM decisions WHERE gid = $1)`, g[:len(g)-2]).Scan(&decided); err != nil {
				return lab.Result{}, err
			}
			if decided {
				verb = "COMMIT"
			}
		}
		if err := finish(ctx, pool, verb, g); err != nil {
			return lab.Result{}, err
		}
		if verb == "COMMIT" {
			committed++
		} else {
			rolledBack++
		}
	}
	if len(gids) > 0 {
		em.Logf("Khôi phục: commit nốt %d, hủy %d", committed, rolledBack)
	}

	var broken, sum int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE a.balance + b.balance <> 100), sum(100 - a.balance - b.balance)
		FROM a_accounts a JOIN b_accounts b USING (id)`).Scan(&broken, &sum); err != nil {
		return lab.Result{}, err
	}
	good := broken == 0
	summary := "Đúng: lần chuyển nào cũng hoặc xong ở cả hai bên, hoặc không xảy ra ở bên nào."
	if !good {
		summary = fmt.Sprintf("Sai: %d lần chuyển chỉ xảy ra ở một bên, %d đồng biến mất.", broken, sum)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "broken", Label: "Chuyển nửa vời", Value: float64(broken), Bad: !good},
		{Key: "lost", Label: "Tiền biến mất", Value: float64(sum), Unit: "đồng", Bad: !good},
		{Key: "crashes", Label: "Lần người điều phối chết", Value: float64(crashes)},
		{Key: "in_doubt", Label: "Transaction treo để lại", Value: float64(len(gids))},
	}}, nil
}

// ---------- bài 2 ----------

func runInDoubt(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if err := labdb.Warm(ctx, pool, 5); err != nil {
		return lab.Result{}, err
	}
	const id = 1
	down := time.Duration(p["down_ms"]) * time.Millisecond
	tx, a, b := names(id)

	start := time.Now()
	if variant == "2pc" {
		if err := prepare(ctx, pool, a, debitA, id); err != nil {
			return lab.Result{}, err
		}
		if err := prepare(ctx, pool, b, creditB, id); err != nil {
			return lab.Result{}, err
		}
		em.Log("Hai bên đã PREPARE và chờ lệnh. Người điều phối chết")
	} else {
		if err := pgx.BeginFunc(ctx, pool, func(t pgx.Tx) error {
			if _, err := t.Exec(ctx, debitA, id); err != nil {
				return err
			}
			_, err := t.Exec(ctx, `INSERT INTO a_outbox VALUES ($1, 100)`, id) // "nhớ cộng 100 ở B"
			return err
		}); err != nil {
			return lab.Result{}, err
		}
		em.Log("A đã commit, kèm một dòng việc cần làm nốt. Người chuyển việc sang B chết")
	}

	// Một khách khác nạp tiền vào cùng tài khoản ở A, ngay lúc này.
	other := make(chan error, 1)
	var waited time.Duration
	go func() {
		t := time.Now()
		_, err := pool.Exec(ctx, `UPDATE a_accounts SET balance = balance + 1 WHERE id = $1`, id)
		waited = time.Since(t)
		other <- err
	}()

	select {
	case <-time.After(down):
	case <-ctx.Done():
		return lab.Result{}, ctx.Err()
	}
	em.Logf("Sau %d ms, người điều phối sống lại", p["down_ms"])
	if variant == "2pc" { // chưa có quyết định thì có quyền chọn. Ở đây hai bên đều đã sẵn sàng nên commit
		if _, err := pool.Exec(ctx, `INSERT INTO decisions VALUES ($1)`, tx); err != nil {
			return lab.Result{}, err
		}
		err = errors.Join(finish(ctx, pool, "COMMIT", a), finish(ctx, pool, "COMMIT", b))
	} else {
		err = pgx.BeginFunc(ctx, pool, func(t pgx.Tx) error { // làm nốt ở B, chống làm trùng bằng inbox
			tag, err := t.Exec(ctx, `INSERT INTO b_inbox VALUES ($1) ON CONFLICT DO NOTHING`, id)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			_, err = t.Exec(ctx, creditB, id)
			return err
		})
	}
	settled := time.Since(start)
	if err := errors.Join(err, <-other); err != nil {
		return lab.Result{}, err
	}
	var balA, balB int
	if err := pool.QueryRow(ctx, `SELECT a.balance, b.balance FROM a_accounts a JOIN b_accounts b USING (id) WHERE id = $1`, id).Scan(&balA, &balB); err != nil {
		return lab.Result{}, err
	}
	em.Logf("Khách kia chờ %.0f ms. Cuối cùng A = %d, B = %d", ms(waited), balA, balB)
	partial := 0.0
	if variant == "outbox" {
		partial = ms(settled)
	}
	right, blocked := balA == 1 && balB == 100, waited > down/2
	summary := fmt.Sprintf("Đúng: khách khác không phải chờ. Đổi lại, tiền ở B tới muộn %.0f ms.", partial)
	if blocked {
		summary = fmt.Sprintf("Sai: khách khác đứng chờ %.0f ms vì một người điều phối không liên quan tới họ.", ms(waited))
	}
	if !right {
		summary = fmt.Sprintf("Sai: số dư cuối cùng A = %d, B = %d.", balA, balB)
	}
	return lab.Result{OK: right && !blocked, Summary: summary, Metrics: []lab.Metric{
		{Key: "wait", Label: "Khách khác phải chờ", Value: ms(waited), Unit: "ms", Bad: blocked},
		{Key: "partial", Label: "Tiền đang đi đường trong", Value: partial, Unit: "ms"},
	}}, nil
}

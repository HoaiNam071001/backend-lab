// Package isolationlevels: chủ đề 05. Tái hiện lost update và write skew ở các isolation level của Postgres.
//
// Hai transaction A và B được điều phối theo thứ tự cố định (không phụ thuộc may rủi), nên kết quả
// lặp lại được. Cần Postgres đang chạy (make up).
package isolationlevels

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

var params = []lab.Param{
	{Key: "rounds", Label: "Số vòng lặp lại", Default: 20, Min: 1, Max: 200},
	{Key: "retries", Label: "Số lần thử lại khi lỗi serialization (40001)", Help: "0 = để lỗi nổi lên, 1 = chạy lại transaction bị hủy", Default: 1, Min: 0, Max: 3},
}

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "05", ID: "lost-update", Order: 1, Badge: "Cơ bản", Title: "Lost update",
		Description: "Hai transaction cùng đọc số dư 100, mỗi bên cộng 10 trong code ứng dụng rồi ghi lại. Kết quả đúng là 120.",
		Needs:       []string{"postgres"},
		Params:      params,
		Variants: []lab.Variant{
			{ID: "read_committed", Label: "READ COMMITTED", Kind: "naive", Help: "Mặc định của Postgres"},
			{ID: "repeatable_read", Label: "REPEATABLE READ", Kind: "solution", Help: "Postgres hủy giao dịch ghi sau với lỗi 40001"},
			{ID: "serializable", Label: "SERIALIZABLE", Kind: "solution"},
			{ID: "rc_for_update", Label: "READ COMMITTED + SELECT FOR UPDATE", Kind: "solution", Help: "Khóa dòng ngay lúc đọc"},
			{ID: "rc_atomic_sql", Label: "READ COMMITTED + UPDATE balance = balance + 10", Kind: "solution", Help: "Không đọc-rồi-ghi trong code ứng dụng"},
		},
		Run: runLostUpdate,
	}, lessonFS, "lesson/lost-update"))
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "05", ID: "write-skew", Order: 2, Badge: "Khó thấy hơn", Title: "Write skew (bác sĩ trực)",
		Description: "Luật: luôn có ít nhất 1 bác sĩ trực. Alice và Bob cùng thấy 2 người đang trực và mỗi người tự nghỉ. Hai transaction ghi vào hai dòng khác nhau nên không đụng nhau.",
		Needs:       []string{"postgres"},
		Params:      params,
		Variants: []lab.Variant{
			{ID: "read_committed", Label: "READ COMMITTED", Kind: "naive"},
			{ID: "repeatable_read", Label: "REPEATABLE READ", Kind: "naive", Help: "Snapshot isolation không chặn được write skew"},
			{ID: "serializable", Label: "SERIALIZABLE", Kind: "solution", Help: "SSI phát hiện vòng phụ thuộc đọc-ghi và hủy một transaction"},
			{ID: "rc_for_update", Label: "READ COMMITTED + SELECT FOR UPDATE", Kind: "solution", Help: "Khóa các dòng đã đọc để người sau phải chờ"},
		},
		Run: runWriteSkew,
	}, lessonFS, "lesson/write-skew"))
}

// ---------- chung ----------

func isoLevel(variant string) pgx.TxIsoLevel {
	switch variant {
	case "repeatable_read":
		return pgx.RepeatableRead
	case "serializable":
		return pgx.Serializable
	default:
		return pgx.ReadCommitted
	}
}

func isSerializationFailure(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "40001"
}

func begin(ctx context.Context, pool *pgxpool.Pool, level pgx.TxIsoLevel) (pgx.Tx, error) {
	return pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: level})
}

type stats struct {
	violations int // số vòng mà bất biến bị phá
	serFails   int // số lần Postgres trả 40001
	retried    int // số lần chạy lại transaction
}

func finish(s stats, rounds int, started time.Time, okText, badText string) lab.Result {
	ms := float64(time.Since(started).Microseconds()) / 1000
	summary := okText
	if s.violations > 0 {
		summary = fmt.Sprintf(badText, s.violations, rounds)
	}
	return lab.Result{
		OK:      s.violations == 0,
		Summary: summary,
		Metrics: []lab.Metric{
			{Key: "rounds", Label: "Số vòng", Value: float64(rounds)},
			{Key: "violations", Label: "Vòng bị sai", Value: float64(s.violations), Bad: s.violations > 0},
			{Key: "serfail", Label: "Lỗi 40001", Value: float64(s.serFails)},
			{Key: "retried", Label: "Lần thử lại", Value: float64(s.retried)},
			{Key: "ms", Label: "Thời gian", Value: ms, Unit: "ms"},
		},
	}
}

// ---------- lost update ----------

const (
	startBalance = 100
	delta        = 10
)

func runLostUpdate(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, err := labdb.Open(ctx, 4)
	if err != nil {
		return lab.Result{}, err
	}
	defer pool.Close()
	for _, q := range []string{
		`DROP TABLE IF EXISTS lab_iso_accounts`,
		`CREATE TABLE lab_iso_accounts (id int PRIMARY KEY, balance bigint NOT NULL)`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			return lab.Result{}, err
		}
	}
	defer pool.Exec(context.Background(), `DROP TABLE IF EXISTS lab_iso_accounts`)

	want := int64(startBalance + 2*delta)
	var s stats
	started := time.Now()
	for r := 0; r < p["rounds"]; r++ {
		if _, err := pool.Exec(ctx, `DELETE FROM lab_iso_accounts`); err != nil {
			return lab.Result{}, err
		}
		if _, err := pool.Exec(ctx, `INSERT INTO lab_iso_accounts VALUES (1, $1)`, startBalance); err != nil {
			return lab.Result{}, err
		}
		narrate := em
		if r > 0 {
			narrate = nil // chỉ kể chi tiết vòng đầu
		}
		if err := lostUpdateRound(ctx, pool, variant, p["retries"], &s, narrate); err != nil {
			return lab.Result{}, err
		}
		var got int64
		if err := pool.QueryRow(ctx, `SELECT balance FROM lab_iso_accounts WHERE id = 1`).Scan(&got); err != nil {
			return lab.Result{}, err
		}
		if got != want {
			s.violations++
			if narrate != nil {
				narrate.Warnf("Kết quả cuối: %d, đáng lẽ phải là %d", got, want)
			}
		} else if narrate != nil {
			narrate.Logf("Kết quả cuối: %d (đúng)", got)
		}
	}
	return finish(s, p["rounds"], started,
		"Đúng: cả hai lần cộng đều được ghi nhận ở mọi vòng.",
		"Sai: mất một lần cộng ở %d/%d vòng."), nil
}

func say(em *lab.Emitter, f string, a ...any) {
	if em != nil {
		em.Logf(f, a...)
	}
}

func lostUpdateRound(ctx context.Context, pool *pgxpool.Pool, variant string, retries int, s *stats, em *lab.Emitter) error {
	read := func(tx pgx.Tx, forUpdate bool) (int64, error) {
		q := `SELECT balance FROM lab_iso_accounts WHERE id = 1`
		if forUpdate {
			q += ` FOR UPDATE`
		}
		var v int64
		return v, tx.QueryRow(ctx, q).Scan(&v)
	}
	write := func(tx pgx.Tx, v int64) error {
		_, err := tx.Exec(ctx, `UPDATE lab_iso_accounts SET balance = $1 WHERE id = 1`, v)
		return err
	}

	switch variant {
	case "rc_atomic_sql":
		for _, who := range []string{"A", "B"} {
			tx, err := begin(ctx, pool, pgx.ReadCommitted)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE lab_iso_accounts SET balance = balance + $1 WHERE id = 1`, delta); err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			if err := tx.Commit(ctx); err != nil {
				return err
			}
			say(em, "%s: UPDATE balance = balance + %d, commit", who, delta)
		}
		return nil

	case "rc_for_update":
		a, err := begin(ctx, pool, pgx.ReadCommitted)
		if err != nil {
			return err
		}
		defer a.Rollback(context.Background())
		ra, err := read(a, true)
		if err != nil {
			return err
		}
		say(em, "A: SELECT ... FOR UPDATE → %d (A giữ khóa dòng)", ra)

		bDone := make(chan error, 1)
		go func() {
			b, err := begin(ctx, pool, pgx.ReadCommitted)
			if err != nil {
				bDone <- err
				return
			}
			defer b.Rollback(context.Background())
			rb, err := read(b, true) // chờ ở đây tới khi A commit
			if err != nil {
				bDone <- err
				return
			}
			say(em, "B: được cấp khóa, đọc %d", rb)
			if err := write(b, rb+delta); err != nil {
				bDone <- err
				return
			}
			bDone <- b.Commit(ctx)
		}()
		time.Sleep(150 * time.Millisecond)
		say(em, "B: SELECT ... FOR UPDATE đang chờ A nhả khóa")
		if err := write(a, ra+delta); err != nil {
			return err
		}
		if err := a.Commit(ctx); err != nil {
			return err
		}
		say(em, "A: ghi %d, commit", ra+delta)
		select {
		case err := <-bDone:
			if err == nil {
				say(em, "B: ghi và commit")
			}
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// READ COMMITTED / REPEATABLE READ / SERIALIZABLE: cùng kịch bản đọc-rồi-ghi trong code ứng dụng.
	level := isoLevel(variant)
	a, err := begin(ctx, pool, level)
	if err != nil {
		return err
	}
	defer a.Rollback(context.Background())
	b, err := begin(ctx, pool, level)
	if err != nil {
		return err
	}
	defer b.Rollback(context.Background())

	ra, err := read(a, false)
	if err != nil {
		return err
	}
	rb, err := read(b, false)
	if err != nil {
		return err
	}
	say(em, "A đọc %d, B đọc %d (cả hai thấy cùng một giá trị)", ra, rb)

	if err := write(a, ra+delta); err != nil {
		return err
	}
	if err := a.Commit(ctx); err != nil {
		return err
	}
	say(em, "A: ghi %d, commit", ra+delta)

	errB := write(b, rb+delta)
	if errB == nil {
		errB = b.Commit(ctx)
	}
	if errB == nil {
		say(em, "B: ghi %d (dựa trên giá trị cũ %d), commit. A bị ghi đè.", rb+delta, rb)
		return nil
	}
	if !isSerializationFailure(errB) {
		return errB
	}
	s.serFails++
	if em != nil {
		em.Warnf("B: Postgres từ chối (40001): %v", errB)
	}
	_ = b.Rollback(ctx)
	for i := 0; i < retries; i++ {
		s.retried++
		say(em, "B: thử lại cả transaction (lần %d)", i+1)
		err := retryLostUpdate(ctx, pool, level, read, write)
		if err == nil {
			say(em, "B: lần thử lại thành công")
			return nil
		}
		if !isSerializationFailure(err) {
			return err
		}
		s.serFails++
	}
	return nil
}

func retryLostUpdate(ctx context.Context, pool *pgxpool.Pool, level pgx.TxIsoLevel,
	read func(pgx.Tx, bool) (int64, error), write func(pgx.Tx, int64) error) error {
	tx, err := begin(ctx, pool, level)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	v, err := read(tx, false)
	if err != nil {
		return err
	}
	if err := write(tx, v+delta); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---------- write skew ----------

func runWriteSkew(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, err := labdb.Open(ctx, 4)
	if err != nil {
		return lab.Result{}, err
	}
	defer pool.Close()
	for _, q := range []string{
		`DROP TABLE IF EXISTS lab_iso_doctors`,
		`CREATE TABLE lab_iso_doctors (name text PRIMARY KEY, on_call boolean NOT NULL)`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			return lab.Result{}, err
		}
	}
	defer pool.Exec(context.Background(), `DROP TABLE IF EXISTS lab_iso_doctors`)

	var s stats
	started := time.Now()
	for r := 0; r < p["rounds"]; r++ {
		if _, err := pool.Exec(ctx, `DELETE FROM lab_iso_doctors`); err != nil {
			return lab.Result{}, err
		}
		if _, err := pool.Exec(ctx, `INSERT INTO lab_iso_doctors VALUES ('alice', true), ('bob', true)`); err != nil {
			return lab.Result{}, err
		}
		narrate := em
		if r > 0 {
			narrate = nil
		}
		if err := writeSkewRound(ctx, pool, variant, p["retries"], &s, narrate); err != nil {
			return lab.Result{}, err
		}
		var onCall int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM lab_iso_doctors WHERE on_call`).Scan(&onCall); err != nil {
			return lab.Result{}, err
		}
		if onCall == 0 {
			s.violations++
			if narrate != nil {
				narrate.Warn("Kết quả cuối: không còn bác sĩ nào trực, phá luật")
			}
		} else if narrate != nil {
			narrate.Logf("Kết quả cuối: còn %d bác sĩ trực (đúng luật)", onCall)
		}
	}
	return finish(s, p["rounds"], started,
		"Đúng: luôn còn ít nhất 1 bác sĩ trực ở mọi vòng.",
		"Sai: không còn ai trực ở %d/%d vòng."), nil
}

func writeSkewRound(ctx context.Context, pool *pgxpool.Pool, variant string, retries int, s *stats, em *lab.Emitter) error {
	// onCall đếm số bác sĩ đang trực; với forUpdate thì khóa luôn các dòng đó.
	onCall := func(tx pgx.Tx, forUpdate bool) (int, error) {
		if !forUpdate {
			var n int
			return n, tx.QueryRow(ctx, `SELECT count(*) FROM lab_iso_doctors WHERE on_call`).Scan(&n)
		}
		rows, err := tx.Query(ctx, `SELECT name FROM lab_iso_doctors WHERE on_call FOR UPDATE`)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			n++
		}
		return n, rows.Err()
	}
	goOff := func(tx pgx.Tx, name string) error {
		_, err := tx.Exec(ctx, `UPDATE lab_iso_doctors SET on_call = false WHERE name = $1`, name)
		return err
	}
	// attempt chạy trọn một transaction cho một bác sĩ: đếm, nếu còn >= 2 thì tự nghỉ.
	attempt := func(level pgx.TxIsoLevel, name string, forUpdate bool) error {
		tx, err := begin(ctx, pool, level)
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())
		n, err := onCall(tx, forUpdate)
		if err != nil {
			return err
		}
		if n >= 2 {
			if err := goOff(tx, name); err != nil {
				return err
			}
		}
		return tx.Commit(ctx)
	}

	if variant == "rc_for_update" {
		a, err := begin(ctx, pool, pgx.ReadCommitted)
		if err != nil {
			return err
		}
		defer a.Rollback(context.Background())
		na, err := onCall(a, true)
		if err != nil {
			return err
		}
		say(em, "A (alice): thấy %d người trực, khóa cả hai dòng", na)

		bDone := make(chan error, 1)
		go func() { bDone <- attempt(pgx.ReadCommitted, "bob", true) }()
		time.Sleep(150 * time.Millisecond)
		say(em, "B (bob): SELECT ... FOR UPDATE đang chờ A")
		if na >= 2 {
			if err := goOff(a, "alice"); err != nil {
				return err
			}
		}
		if err := a.Commit(ctx); err != nil {
			return err
		}
		say(em, "A: alice nghỉ, commit")
		select {
		case err := <-bDone:
			if err == nil {
				say(em, "B: được khóa, thấy chỉ còn 1 người trực nên bob không nghỉ")
			}
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	level := isoLevel(variant)
	a, err := begin(ctx, pool, level)
	if err != nil {
		return err
	}
	defer a.Rollback(context.Background())
	b, err := begin(ctx, pool, level)
	if err != nil {
		return err
	}
	defer b.Rollback(context.Background())

	na, err := onCall(a, false)
	if err != nil {
		return err
	}
	nb, err := onCall(b, false)
	if err != nil {
		return err
	}
	say(em, "A (alice) thấy %d người trực, B (bob) thấy %d người trực", na, nb)

	if na >= 2 {
		if err := goOff(a, "alice"); err != nil {
			return err
		}
	}
	if err := a.Commit(ctx); err != nil {
		return err
	}
	say(em, "A: alice nghỉ, commit")

	var errB error
	if nb >= 2 {
		errB = goOff(b, "bob")
	}
	if errB == nil {
		errB = b.Commit(ctx)
	}
	if errB == nil {
		say(em, "B: bob nghỉ, commit (dựa trên con số %d đã cũ)", nb)
		return nil
	}
	if !isSerializationFailure(errB) {
		return errB
	}
	s.serFails++
	if em != nil {
		em.Warnf("B: Postgres từ chối (40001): %v", errB)
	}
	_ = b.Rollback(ctx)
	for i := 0; i < retries; i++ {
		s.retried++
		say(em, "B: thử lại cả transaction (lần %d), lần này sẽ thấy alice đã nghỉ", i+1)
		err := attempt(level, "bob", false)
		if err == nil {
			say(em, "B: lần thử lại xong, bob thấy chỉ còn 1 người nên không nghỉ")
			return nil
		}
		if !isSerializationFailure(err) {
			return err
		}
		s.serFails++
	}
	return nil
}

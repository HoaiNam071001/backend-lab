// Package mvcc: chủ đề 07. Dead tuple, bảng phình và vì sao transaction dài làm vacuum vô dụng.
package mvcc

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
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "07", ID: "bloat", Order: 1, Badge: "Bảng phình",
		Title:       "Chỉ UPDATE mà bảng to gấp nhiều lần",
		Description: "Số dòng không đổi, chỉ sửa đi sửa lại một cột. Vì sao file trên đĩa cứ lớn dần?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số dòng", Default: 10000, Min: 100, Max: 200000},
			{Key: "rounds", Label: "Số lượt sửa cả bảng", Default: 20, Min: 3, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "no-vacuum", Label: "Tắt autovacuum", Kind: "naive"},
			{ID: "vacuum", Label: "VACUUM đều đặn", Kind: "solution"},
			{ID: "hot", Label: "Chừa chỗ trong trang (fillfactor 50)", Kind: "solution"},
		},
		Run: runBloat,
	}, lessonFS, "lesson/bloat"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "07", ID: "long-tx", Order: 2, Badge: "Transaction dài",
		Title:       "Một báo cáo làm vacuum bó tay",
		Description: "VACUUM vẫn chạy đều, nhưng có ai đó mở một transaction rồi để đấy.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số dòng", Default: 5000, Min: 100, Max: 50000},
			{Key: "rounds", Label: "Số lượt sửa cả bảng", Default: 30, Min: 20, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "one-long-tx", Label: "Báo cáo giữ một transaction từ đầu đến cuối", Kind: "naive"},
			{ID: "short-batches", Label: "Báo cáo đọc từng phần, mỗi phần một transaction", Kind: "solution"},
			{ID: "idle-timeout", Label: "Tự ngắt transaction bỏ quên", Kind: "solution"},
		},
		Run: runLongTx,
	}, lessonFS, "lesson/long-tx"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// noParallel tắt parallel query, để thời gian đọc bảng chỉ phản ánh số trang chứ không lẫn thời gian bật worker.
func noParallel(cfg *pgxpool.Config) {
	cfg.ConnConfig.RuntimeParams["max_parallel_workers_per_gather"] = "0"
}

// setup tạo bảng accounts. Autovacuum tắt cho riêng bảng này để thí nghiệm tự quyết định lúc nào dọn.
func setup(ctx context.Context, pool *pgxpool.Pool, rows, fillfactor int) error {
	_, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE accounts (id int PRIMARY KEY, balance int NOT NULL, note text NOT NULL)
			WITH (autovacuum_enabled = off, fillfactor = %d);
		INSERT INTO accounts SELECT i, 0, repeat('x', 100) FROM generate_series(1, %d) i`, fillfactor, rows))
	return err
}

type stats struct {
	kb   float64 // kích thước bảng trên đĩa, chưa tính index
	dead int64   // dead tuple còn lại theo lần VACUUM gần nhất
}

func measure(ctx context.Context, pool *pgxpool.Pool) (s stats, err error) {
	err = pool.QueryRow(ctx, `
		SELECT pg_relation_size('accounts') / 1024.0, coalesce(n_dead_tup, 0)
		FROM pg_stat_user_tables WHERE relid = 'accounts'::regclass`).Scan(&s.kb, &s.dead)
	return s, err
}

const bump = `UPDATE accounts SET balance = balance + 1`

// scanMs đo thời gian đọc hết bảng, trung bình 20 lần (một lần quá ngắn so với độ mịn của đồng hồ).
func scanMs(ctx context.Context, pool *pgxpool.Pool) (float64, error) {
	const times = 20
	// Lần đọc đầu tiên sau khi ghi còn phải đánh dấu lại từng dòng (hint bit) nên không tính.
	if _, err := pool.Exec(ctx, `SELECT sum(balance) FROM accounts`); err != nil {
		return 0, err
	}
	t := time.Now()
	for range times {
		var sum int64
		if err := pool.QueryRow(ctx, `SELECT sum(balance) FROM accounts`).Scan(&sum); err != nil {
			return 0, err
		}
	}
	return ms(time.Since(t)) / times, nil
}

// ---------- bài 1 ----------

func runBloat(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "07", 2, noParallel)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	fill := 100
	if variant == "hot" {
		fill = 50
	}
	if err := setup(ctx, pool, p["rows"], fill); err != nil {
		return lab.Result{}, err
	}
	before, err := measure(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	em.Logf("%d dòng, bảng %.0f KB", p["rows"], before.kb)

	for i := 1; i <= p["rounds"]; i++ {
		if _, err := pool.Exec(ctx, bump); err != nil {
			return lab.Result{}, err
		}
		if variant == "vacuum" {
			if _, err := pool.Exec(ctx, `VACUUM accounts`); err != nil {
				return lab.Result{}, err
			}
		}
		if i == 1 || i%max(1, p["rounds"]/4) == 0 {
			s, err := measure(ctx, pool)
			if err != nil {
				return lab.Result{}, err
			}
			em.Logf("sau lượt %3d: %.0f KB", i, s.kb)
		}
	}
	after, err := measure(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	scan, err := scanMs(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	if variant == "no-vacuum" { // dọn muộn: file có nhỏ lại không?
		if _, err := pool.Exec(ctx, `VACUUM accounts`); err != nil {
			return lab.Result{}, err
		}
		s, err := measure(ctx, pool)
		if err != nil {
			return lab.Result{}, err
		}
		em.Logf("VACUUM một lần sau cùng: bảng vẫn %.0f KB, chỗ trống được dùng lại chứ không trả cho hệ điều hành", s.kb)
	}

	growth := after.kb / before.kb
	bad := growth > 3
	summary := fmt.Sprintf("Đúng: bảng dừng ở %.1f lần kích thước ban đầu.", growth)
	if bad {
		summary = fmt.Sprintf("Sai: số dòng không đổi mà bảng to gấp %.0f lần.", growth)
	}
	return lab.Result{OK: !bad, Summary: summary, Metrics: []lab.Metric{
		{Key: "before", Label: "Bảng lúc đầu", Value: before.kb, Unit: "KB"},
		{Key: "after", Label: "Bảng lúc cuối", Value: after.kb, Unit: "KB", Bad: bad},
		{Key: "growth", Label: "To gấp", Value: growth, Unit: "lần", Bad: bad},
		{Key: "scan", Label: "Đọc hết bảng", Value: scan, Unit: "ms"},
	}}, nil
}

// ---------- bài 2 ----------

func runLongTx(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "07", 4, noParallel)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	rows := p["rows"]
	if err := setup(ctx, pool, rows, 100); err != nil {
		return lab.Result{}, err
	}
	before, err := measure(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}

	// Phía báo cáo: mở trước khi các lượt sửa bắt đầu.
	stop := make(chan struct{})
	report := make(chan error, 1)
	if variant == "short-batches" {
		go func() { report <- reportInBatches(ctx, pool, stop) }()
	} else {
		tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
		if err != nil {
			return lab.Result{}, err
		}
		if variant == "idle-timeout" {
			if _, err := tx.Exec(ctx, `SET LOCAL idle_in_transaction_session_timeout = '200ms'`); err != nil {
				return lab.Result{}, err
			}
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM accounts`).Scan(&n); err != nil {
			return lab.Result{}, err
		}
		em.Logf("Báo cáo đọc %d dòng rồi để transaction mở, không làm gì thêm", n)
		go func() {
			<-stop
			report <- tx.Rollback(context.WithoutCancel(ctx))
		}()
	}

	work := func() error {
		for i := 1; i <= p["rounds"]; i++ {
			if _, err := pool.Exec(ctx, bump); err != nil {
				return err
			}
			if _, err := pool.Exec(ctx, `VACUUM accounts`); err != nil {
				return err
			}
			if i%max(1, p["rounds"]/3) == 0 {
				s, err := measure(ctx, pool)
				if err != nil {
					return err
				}
				em.Logf("sau lượt %3d (đã VACUUM): còn %d dead tuple, bảng %.0f KB", i, s.dead, s.kb)
			}
			time.Sleep(20 * time.Millisecond)
		}
		return logOldest(ctx, pool, em)
	}
	workErr := work()
	after, err := measure(ctx, pool)
	scan, scanErr := scanMs(ctx, pool)
	close(stop)
	if e := <-report; e != nil && variant == "idle-timeout" {
		em.Logf("Transaction bỏ quên đã bị Postgres ngắt: %v", e)
	} else {
		workErr = errors.Join(workErr, e)
	}
	if err := errors.Join(workErr, err, scanErr); err != nil {
		return lab.Result{}, err
	}

	bad := after.dead > int64(rows)
	summary := "Đúng: vacuum dọn được, dead tuple không dồn lại."
	if bad {
		summary = fmt.Sprintf("Sai: vacuum chạy %d lần mà vẫn còn %d dead tuple, gấp %d lần số dòng thật.", p["rounds"], after.dead, after.dead/int64(rows))
	}
	return lab.Result{OK: !bad, Summary: summary, Metrics: []lab.Metric{
		{Key: "dead", Label: "Dead tuple còn lại", Value: float64(after.dead), Bad: bad},
		{Key: "growth", Label: "Bảng to gấp", Value: after.kb / before.kb, Unit: "lần", Bad: bad},
		{Key: "scan", Label: "Đọc hết bảng", Value: scan, Unit: "ms"},
	}}, nil
}

// reportInBatches đọc bảng theo từng 500 dòng, mỗi phần một câu lệnh riêng, lặp tới khi được bảo dừng.
func reportInBatches(ctx context.Context, pool *pgxpool.Pool, stop <-chan struct{}) error {
	last := 0
	for {
		select {
		case <-stop:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		var next *int
		if err := pool.QueryRow(ctx, `
			SELECT max(id) FROM (SELECT id FROM accounts WHERE id > $1 ORDER BY id LIMIT 500) t`, last).Scan(&next); err != nil {
			return err
		}
		if last = 0; next != nil {
			last = *next
		}
		time.Sleep(5 * time.Millisecond) // xử lý phần vừa đọc, không giữ transaction nào
	}
}

// logOldest in ra session đang giữ snapshot cũ nhất: chính là câu cần chạy khi vacuum không dọn được.
func logOldest(ctx context.Context, pool *pgxpool.Pool, em *lab.Emitter) error {
	var pid, age int
	var state string
	err := pool.QueryRow(ctx, `
		SELECT pid, coalesce(state, ''), age(backend_xmin)
		FROM pg_stat_activity
		WHERE backend_xmin IS NOT NULL AND pid <> pg_backend_pid() AND datname = current_database()
		ORDER BY age(backend_xmin) DESC LIMIT 1`).Scan(&pid, &state, &age)
	if errors.Is(err, pgx.ErrNoRows) {
		em.Log("pg_stat_activity: không ai giữ snapshot cũ")
		return nil
	}
	if err == nil {
		em.Logf("pg_stat_activity: pid %d, trạng thái %q, giữ snapshot cũ %d transaction", pid, state, age)
	}
	return err
}

// Package xidwrap: chủ đề 48. Postgres đánh số transaction bằng 32 bit. Số sắp hết thì chuyện gì xảy ra, và vì sao phải freeze.
package xidwrap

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
		Topic: "48", ID: "circle", Order: 1, Badge: "Vì sao có chuyện này",
		Title:       "Đồng hồ quay hết vòng, dữ liệu cũ biến mất",
		Description: "Mô phỏng Postgres với số transaction chỉ 16 bit thay vì 32, để thấy lúc hết số ngay trong một giây.",
		Params: []lab.Param{
			{Key: "txs", Label: "Số transaction ghi", Help: "Số 16 bit: một dòng chỉ thấy được trong 32.767 transaction kế tiếp", Default: 50000, Min: 40000, Max: 200000},
			{Key: "freeze_every", Label: "Bao nhiêu transaction thì freeze", Help: "Chỉ dùng cho bản có freeze", Default: 10000, Min: 1000, Max: 20000},
		},
		Variants: []lab.Variant{
			{ID: "no-guard", Label: "Không làm gì", Kind: "naive"},
			{ID: "stop", Label: "Gần hết số thì từ chối ghi", Kind: "naive"},
			{ID: "freeze", Label: "Freeze đều đặn", Kind: "solution"},
		},
		Run: runCircle,
	}, lessonFS, "lesson/circle"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "48", ID: "age", Order: 2, Badge: "Trên Postgres thật",
		Title:       "Theo dõi tuổi của bảng",
		Description: "Đốt hàng chục nghìn số transaction trên Postgres rồi xem age(relfrozenxid) của một bảng.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "burn", Label: "Số transaction sẽ đốt", Default: 50000, Min: 10000, Max: 500000},
		},
		Variants: []lab.Variant{
			{ID: "no-vacuum", Label: "Không ai vacuum", Kind: "naive"},
			{ID: "long-tx", Label: "Có vacuum, nhưng có transaction bỏ quên", Kind: "naive"},
			{ID: "freeze", Label: "Vacuum freeze, không ai cản", Kind: "solution"},
		},
		Run: runAge,
	}, lessonFS, "lesson/age"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "48", ID: "burn-rate", Order: 3, Badge: "Tốc độ đốt",
		Title:       "Ai đang tiêu hết số transaction?",
		Description: "Cùng ghi vài nghìn dòng, ba cách viết code tốn số transaction khác nhau hàng nghìn lần.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số dòng", Default: 3000, Min: 500, Max: 20000},
			{Key: "batch", Label: "Mỗi lô bao nhiêu dòng", Default: 1000, Min: 50, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "row-by-row", Label: "Mỗi dòng một transaction", Kind: "naive"},
			{ID: "savepoint", Label: "Một transaction, mỗi dòng một savepoint", Kind: "naive"},
			{ID: "batch", Label: "Ghi theo lô", Kind: "solution"},
		},
		Run: runBurnRate,
	}, lessonFS, "lesson/burn-rate"))
}

// ---------- bài 1 ----------

// xid là số transaction 16 bit: sau 65535 thì quay về 0. Postgres thật dùng 32 bit.
type xid uint16

// older cho biết a có trước b không. Trên vòng tròn không có số lớn nhỏ, chỉ có "đi nửa vòng về phía nào thì gần hơn".
// Đây là cách Postgres so sánh trong TransactionIdPrecedes.
func older(a, b xid) bool { return int16(a-b) < 0 }

type row struct {
	xmin   xid
	frozen bool // đã đánh dấu "cũ hơn mọi transaction", không so số nữa
}

func runCircle(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const safety = 1000 // chừa lại chừng này số thì ngừng nhận ghi
	var (
		rows     []row
		now      xid
		oldest   int // chỉ số dòng cũ nhất chưa freeze: các dòng xếp theo thứ tự ghi
		rejected int
	)
	for i := range p["txs"] {
		if i%10000 == 0 && ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		if variant == "stop" && oldest < len(rows) && int(now-rows[oldest].xmin) >= 1<<15-safety {
			if rejected++; rejected == 1 {
				em.Warnf("transaction %d: database từ chối nhận lệnh ghi để khỏi mất dữ liệu", i)
			}
			continue // không cấp số mới, nên đứng yên mãi ở đây
		}
		rows = append(rows, row{xmin: now})
		now++
		if variant == "freeze" && i%p["freeze_every"] == 0 {
			for oldest < len(rows) && older(rows[oldest].xmin, now-100) {
				rows[oldest].frozen = true
				oldest++
			}
		}
	}
	lost, first := 0, -1
	for i, r := range rows {
		if !r.frozen && !older(r.xmin, now) {
			if lost++; first < 0 {
				first = i
			}
		}
	}
	if lost > 0 {
		em.Warnf("Dòng ghi đầu tiên mang số %d, bây giờ là số %d: so ra thì dòng đó thuộc về TƯƠNG LAI, nên không ai thấy", rows[first].xmin, now)
	}
	em.Logf("Đã ghi %d dòng, còn nhìn thấy %d dòng", len(rows), len(rows)-lost)
	good := lost == 0 && rejected == 0
	summary := fmt.Sprintf("Đúng: cả %d dòng còn nguyên dù số đã quay hết vòng.", len(rows))
	switch {
	case lost > 0:
		summary = fmt.Sprintf("Sai: %d dòng cũ biến mất khỏi mọi câu SELECT.", lost)
	case rejected > 0:
		summary = fmt.Sprintf("Không mất dữ liệu, nhưng %d lần ghi bị từ chối: hệ thống ngừng hoạt động.", rejected)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "written", Label: "Dòng đã ghi", Value: float64(len(rows))},
		{Key: "lost", Label: "Dòng biến mất", Value: float64(lost), Bad: lost > 0},
		{Key: "rejected", Label: "Lần ghi bị từ chối", Value: float64(rejected), Bad: rejected > 0},
	}}, nil
}

// ---------- bài 2 ----------

// asyncCommit: không chờ ghi đĩa mỗi lần commit, vì ở đây chỉ cần tiêu số transaction cho nhanh.
func asyncCommit(cfg *pgxpool.Config) {
	cfg.ConnConfig.RuntimeParams["synchronous_commit"] = "off"
}

// burnXIDs tiêu n số transaction ngay trong server.
func burnXIDs(ctx context.Context, pool *pgxpool.Pool, n int) error {
	_, err := pool.Exec(ctx, fmt.Sprintf(`
		DO $$ BEGIN
			FOR i IN 1..%d LOOP
				PERFORM pg_current_xact_id(); -- hỏi số tức là bắt Postgres phát một số mới
				COMMIT;
			END LOOP;
		END $$`, n))
	return err
}

func runAge(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "48", 3, asyncCommit)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `
		CREATE TABLE messages (id int PRIMARY KEY, body text NOT NULL) WITH (autovacuum_enabled = off);
		INSERT INTO messages SELECT i, 'xin chào' FROM generate_series(1, 1000) i`); err != nil {
		return lab.Result{}, err
	}
	if variant == "long-tx" {
		tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
		if err != nil {
			return lab.Result{}, err
		}
		defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM messages`).Scan(&n); err != nil {
			return lab.Result{}, err
		}
		em.Log("Có người mở transaction đọc một câu rồi đi ăn trưa")
	}

	const rounds = 5
	age := 0
	for i := 1; i <= rounds; i++ {
		if err := burnXIDs(ctx, pool, p["burn"]/rounds); err != nil {
			return lab.Result{}, err
		}
		if variant != "no-vacuum" {
			if _, err := pool.Exec(ctx, `VACUUM (FREEZE) messages`); err != nil {
				return lab.Result{}, err
			}
		}
		if err := pool.QueryRow(ctx, `SELECT age(relfrozenxid) FROM pg_class WHERE oid = 'messages'::regclass`).Scan(&age); err != nil {
			return lab.Result{}, err
		}
		em.Logf("đã đốt %d: age(relfrozenxid) = %d", i*(p["burn"]/rounds), age)
	}
	var pid, held int
	err = pool.QueryRow(ctx, `
		SELECT pid, age(backend_xmin) FROM pg_stat_activity
		WHERE backend_xmin IS NOT NULL AND pid <> pg_backend_pid() AND datname = current_database()
		ORDER BY age(backend_xmin) DESC LIMIT 1`).Scan(&pid, &held)
	switch {
	case err == nil:
		em.Warnf("Thủ phạm: pid %d đang giữ ảnh cũ %d transaction", pid, held)
	case !errors.Is(err, pgx.ErrNoRows):
		return lab.Result{}, err
	}

	limit := p["burn"] / 2
	good := age < limit
	summary := fmt.Sprintf("Đúng: tuổi của bảng về lại %d sau mỗi lần freeze.", age)
	if !good {
		summary = fmt.Sprintf("Sai: tuổi của bảng lên %d và cứ thế tăng, không có gì kéo xuống.", age)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "age", Label: "age(relfrozenxid)", Value: float64(age), Bad: !good},
		{Key: "burned", Label: "Số transaction đã đốt", Value: float64(p["burn"])},
	}}, nil
}

// ---------- bài 3 ----------

const lifetime = 2_100_000_000 // khoảng nửa vòng 32 bit

func runBurnRate(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "48", 2, asyncCommit)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `CREATE TABLE messages (id int PRIMARY KEY, body text NOT NULL)`); err != nil {
		return lab.Result{}, err
	}
	next := func() (n int64, err error) { // số kế tiếp sẽ phát, đọc mà không tiêu số nào
		err = pool.QueryRow(ctx, `SELECT pg_snapshot_xmax(pg_current_snapshot())::text::bigint`).Scan(&n)
		return n, err
	}
	before, err := next()
	if err != nil {
		return lab.Result{}, err
	}
	const insert = `INSERT INTO messages VALUES ($1, 'xin chào')`
	rows := p["rows"]
	switch variant {
	case "row-by-row":
		for i := range rows {
			if _, err = pool.Exec(ctx, insert, i); err != nil {
				break
			}
		}
	case "savepoint":
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			for i := range rows {
				// Transaction lồng trong pgx là SAVEPOINT: dòng này lỗi thì các dòng khác vẫn giữ.
				if err := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error { _, err := sp.Exec(ctx, insert, i); return err }); err != nil {
					return err
				}
			}
			return nil
		})
	case "batch":
		for from := 0; from < rows && err == nil; from += p["batch"] {
			_, err = pool.Exec(ctx, `INSERT INTO messages SELECT i, 'xin chào' FROM generate_series($1::int, $2::int) i`, from, min(from+p["batch"], rows)-1)
		}
	}
	if err != nil {
		return lab.Result{}, err
	}
	after, err := next()
	if err != nil {
		return lab.Result{}, err
	}
	used := float64(after - before)
	days := lifetime / (1000 * used / float64(rows)) / 86400
	em.Logf("Ghi %d dòng, tiêu %.0f số transaction", rows, used)
	em.Logf("Với 1.000 dòng/giây thì %.0f ngày là hết nửa vòng, nếu không freeze kịp", days)
	good := used <= float64(rows)/10
	summary := fmt.Sprintf("Đúng: %d dòng chỉ tốn %.0f số.", rows, used)
	if !good {
		summary = fmt.Sprintf("Phung phí: %d dòng tốn %.0f số transaction.", rows, used)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "used", Label: "Số transaction đã tiêu", Value: used, Bad: !good},
		{Key: "days", Label: "Hết nửa vòng sau (1.000 dòng/s)", Value: days, Unit: "ngày", Bad: !good},
	}}, nil
}

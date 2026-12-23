// Package explainindex: chủ đề 02. Đọc EXPLAIN (ANALYZE, BUFFERS) và chọn index đúng.
//
// Thước đo chính là số trang (8 KB) phải đọc, vì nó lặp lại được; thời gian thì dao động theo cache và máy.
package explainindex

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

var rowsParam = []lab.Param{
	{Key: "rows", Label: "Số dòng trong bảng", Help: "Bảng được tạo lại mỗi lần chạy, 1 triệu dòng mất vài giây", Default: 200000, Min: 100000, Max: 2000000},
}

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "02", ID: "composite", Order: 1, Badge: "Cơ bản",
		Title:       "Index nhiều cột: thứ tự cột quyết định tất cả",
		Description: "Lấy 20 đơn mới nhất của một user trong bảng orders.",
		Needs:       []string{"postgres"},
		Params:      rowsParam,
		Variants: []lab.Variant{
			{ID: "no-index", Label: "Không có index", Kind: "naive"},
			{ID: "wrong-order", Label: "Index (created_at, user_id)", Kind: "naive"},
			{ID: "right-order", Label: "Index (user_id, created_at)", Kind: "solution"},
			{ID: "covering", Label: "Thêm INCLUDE (total): covering index", Kind: "solution"},
		},
		Run: runComposite,
	}, lessonFS, "lesson/composite"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "02", ID: "partial", Order: 2, Badge: "Partial index",
		Title:       "Chỉ đánh index những dòng cần tìm",
		Description: "Tìm đơn đang chờ xử lý. Chỉ 1% số đơn ở trạng thái pending.",
		Needs:       []string{"postgres"},
		Params:      rowsParam,
		Variants: []lab.Variant{
			{ID: "full", Label: "Index mọi dòng (status, created_at)", Kind: "naive"},
			{ID: "partial", Label: "Index có WHERE status = 'pending'", Kind: "solution"},
		},
		Run: runPartial,
	}, lessonFS, "lesson/partial"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "02", ID: "seq-scan", Order: 3, Badge: "Khi planner bỏ qua index",
		Title:       "Seq scan không phải lúc nào cũng xấu",
		Description: "Tính tổng tiền của 99% số đơn. Có index trên status mà planner không dùng.",
		Needs:       []string{"postgres"},
		Params:      rowsParam,
		Variants: []lab.Variant{
			{ID: "force-index", Label: "Ép dùng index", Kind: "naive"},
			{ID: "planner", Label: "Để planner tự chọn (seq scan)", Kind: "solution"},
			{ID: "covering", Label: "Covering index + random_page_cost cho SSD", Kind: "solution"},
		},
		Run: runSeqScan,
	}, lessonFS, "lesson/seq-scan"))
}

// seed tạo bảng orders: mỗi user có 100 đơn rải đều trong một năm, 1% đơn đang pending.
func seed(ctx context.Context, pool *pgxpool.Pool, rows int, em *lab.Emitter) error {
	start := time.Now()
	for _, q := range []string{
		`CREATE TABLE orders (
			id         bigint PRIMARY KEY,
			user_id    int NOT NULL,
			status     text NOT NULL,
			created_at timestamptz NOT NULL,
			total      int NOT NULL,
			note       text NOT NULL
		)`,
		// Nhân với số nguyên tố rồi lấy dư để rải dữ liệu đều mà lần nào cũng như nhau.
		fmt.Sprintf(`INSERT INTO orders
			SELECT i,
			       (i * 7919) %% %d,
			       CASE WHEN i %% 100 = 0 THEN 'pending' ELSE 'done' END,
			       timestamptz '2026-01-01' + ((i * 104729) %% %d) * (interval '365 days' / %d),
			       (i * 31) %% 1000,
			       repeat('x', 80)
			FROM generate_series(1::bigint, %d) AS i`, rows/100, rows, rows, rows),
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			return err
		}
	}
	em.Logf("Đã tạo %d đơn hàng trong %.1f s", rows, time.Since(start).Seconds())
	return nil
}

// plan là phần cần dùng trong EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON).
type plan struct {
	NodeType string  `json:"Node Type"`
	Index    string  `json:"Index Name"`
	Rows     float64 `json:"Actual Rows"`
	Loops    float64 `json:"Actual Loops"`
	Removed  float64 `json:"Rows Removed by Filter"`
	Hit      int     `json:"Shared Hit Blocks"`
	Read     int     `json:"Shared Read Blocks"`
	Children []plan  `json:"Plans"`
}

func (p plan) pages() int { return p.Hit + p.Read } // node gốc đã cộng dồn các node con

// scan trả node đọc bảng (lá của cây).
func (p plan) scan() plan {
	for len(p.Children) > 0 {
		p = p.Children[0]
	}
	return p
}

func (p plan) scanName() string {
	s := p.scan()
	if s.Index != "" {
		return s.NodeType + " trên " + s.Index
	}
	return s.NodeType
}

// explain chạy EXPLAIN ANALYZE, in kế hoạch dạng chữ ra log và trả số liệu.
func explain(ctx context.Context, tx pgx.Tx, em *lab.Emitter, query string) (plan, float64, error) {
	rows, err := tx.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF) "+query)
	if err != nil {
		return plan{}, 0, err
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return plan{}, 0, err
	}
	em.Log("EXPLAIN (ANALYZE, BUFFERS):\n" + strings.Join(lines, "\n"))

	var raw []byte
	if err := tx.QueryRow(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+query).Scan(&raw); err != nil {
		return plan{}, 0, err
	}
	var out []struct {
		Plan plan    `json:"Plan"`
		Ms   float64 `json:"Execution Time"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return plan{}, 0, err
	}
	return out[0].Plan, out[0].Ms, nil
}

// experiment dựng bảng, chạy ddl, rồi EXPLAIN query với các thiết lập set (chỉ trong transaction này).
func experiment(ctx context.Context, rows int, em *lab.Emitter, ddl, set, query string, after func(pgx.Tx) error) (plan, float64, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "02", 2, nil)
	if err != nil {
		return plan{}, 0, err
	}
	defer cleanup()
	if err := seed(ctx, pool, rows, em); err != nil {
		return plan{}, 0, err
	}
	if ddl != "" {
		em.Log(ddl)
		if _, err := pool.Exec(ctx, ddl); err != nil {
			return plan{}, 0, err
		}
	}
	// VACUUM cập nhật visibility map (cần cho index-only scan), ANALYZE cập nhật thống kê cho planner.
	if _, err := pool.Exec(ctx, `VACUUM (ANALYZE) orders`); err != nil {
		return plan{}, 0, err
	}
	var (
		pl plan
		t  float64
	)
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Tắt song song để kế hoạch dễ đọc và giống nhau trên mọi máy.
		if _, err := tx.Exec(ctx, "SET LOCAL max_parallel_workers_per_gather = 0;"+set); err != nil {
			return err
		}
		if pl, t, err = explain(ctx, tx, em, query); err != nil {
			return err
		}
		if after != nil {
			return after(tx)
		}
		return nil
	})
	return pl, t, err
}

func planMetrics(p plan, t float64, bad bool) []lab.Metric {
	return []lab.Metric{
		{Key: "pages", Label: "Trang phải đọc (8 KB)", Value: float64(p.pages()), Bad: bad},
		{Key: "removed", Label: "Dòng đọc xong rồi bỏ", Value: p.scan().Removed},
		{Key: "ms", Label: "Thời gian chạy query", Value: t, Unit: "ms"},
	}
}

// ---------- bài 1 ----------

const maxPages = 50

func runComposite(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	ddl := map[string]string{
		"no-index":    "",
		"wrong-order": `CREATE INDEX orders_idx ON orders (created_at, user_id)`,
		"right-order": `CREATE INDEX orders_idx ON orders (user_id, created_at)`,
		"covering":    `CREATE INDEX orders_idx ON orders (user_id, created_at) INCLUDE (total)`,
	}[variant]
	pl, t, err := experiment(ctx, p["rows"], em, ddl, "",
		`SELECT created_at, total FROM orders WHERE user_id = 42 ORDER BY created_at DESC LIMIT 20`, nil)
	if err != nil {
		return lab.Result{}, err
	}
	ok := pl.pages() <= maxPages
	summary := fmt.Sprintf("Đúng: %s, đọc %d trang để lấy 20 dòng.", pl.scanName(), pl.pages())
	if !ok {
		summary = fmt.Sprintf("Sai: %s, phải đọc %d trang chỉ để lấy 20 dòng.", pl.scanName(), pl.pages())
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: planMetrics(pl, t, !ok)}, nil
}

// ---------- bài 2 ----------

func runPartial(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	ddl := `CREATE INDEX orders_idx ON orders (status, created_at)`
	if variant == "partial" {
		ddl = `CREATE INDEX orders_idx ON orders (created_at) WHERE status = 'pending'`
	}
	var entries, pending, bytes float64
	pl, t, err := experiment(ctx, p["rows"], em, ddl, "",
		`SELECT id, created_at FROM orders WHERE status = 'pending' ORDER BY created_at LIMIT 20`,
		func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT
				(SELECT reltuples FROM pg_class WHERE oid = 'orders_idx'::regclass),
				(SELECT count(*) FROM orders WHERE status = 'pending'),
				pg_relation_size('orders_idx')`).Scan(&entries, &pending, &bytes)
		})
	if err != nil {
		return lab.Result{}, err
	}
	ok := entries <= 2*pending
	summary := fmt.Sprintf("Đúng: index chỉ chứa %.0f dòng, đúng những dòng query cần.", entries)
	if !ok {
		summary = fmt.Sprintf("Lãng phí: index chứa %.0f dòng để phục vụ %.0f dòng pending.", entries, pending)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: append(planMetrics(pl, t, false),
		lab.Metric{Key: "entries", Label: "Số dòng trong index", Value: entries, Bad: !ok},
		lab.Metric{Key: "size", Label: "Kích thước index", Value: bytes / 1024, Unit: "KB", Bad: !ok},
	)}, nil
}

// ---------- bài 3 ----------

func runSeqScan(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	ddl := `CREATE INDEX orders_idx ON orders (status, created_at)`
	set := ""
	switch variant {
	case "force-index":
		set = `SET LOCAL enable_seqscan = off; SET LOCAL enable_bitmapscan = off`
	case "covering":
		ddl = `CREATE INDEX orders_idx ON orders (status) INCLUDE (total)`
		// Mặc định 4.0 là cho đĩa quay: planner nghĩ đọc index đắt nên vẫn chọn seq scan.
		set = `SET LOCAL random_page_cost = 1.1`
	}
	var tablePages int
	pl, t, err := experiment(ctx, p["rows"], em, ddl, set,
		`SELECT sum(total) FROM orders WHERE status = 'done'`,
		func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT relpages FROM pg_class WHERE oid = 'orders'::regclass`).Scan(&tablePages)
		})
	if err != nil {
		return lab.Result{}, err
	}
	// Cho dư 5%: seq scan đọc đúng bằng cả bảng.
	ok := float64(pl.pages()) <= 1.05*float64(tablePages)
	summary := fmt.Sprintf("Đúng: %s, đọc %d trang, bảng có %d trang.", pl.scanName(), pl.pages(), tablePages)
	if !ok {
		summary = fmt.Sprintf("Sai: %s, chạm %d lượt trang trong khi cả bảng chỉ có %d trang.", pl.scanName(), pl.pages(), tablePages)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: append(planMetrics(pl, t, !ok),
		lab.Metric{Key: "table", Label: "Trang của cả bảng", Value: float64(tablePages)},
	)}, nil
}

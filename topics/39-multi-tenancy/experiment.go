// Package multitenancy: chủ đề 39. Nhiều khách hàng dùng chung bảng: không được thấy dữ liệu của nhau, và không làm chậm nhau.
package multitenancy

import (
	"context"
	"embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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
		Topic: "39", ID: "leak", Order: 1, Badge: "Row-level security",
		Title:       "Quên một chữ WHERE, lộ dữ liệu mọi khách hàng",
		Description: "Năm câu query, bốn câu có lọc theo khách hàng. Câu thứ năm do người mới viết.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "tenants", Label: "Số khách hàng", Default: 20, Min: 2, Max: 200},
			{Key: "orders", Label: "Đơn mỗi khách", Default: 50, Min: 1, Max: 500},
		},
		Variants: []lab.Variant{
			{ID: "where", Label: "Nhớ viết WHERE tenant_id", Kind: "naive"},
			{ID: "rls-superuser", Label: "Bật RLS, app vẫn dùng tài khoản superuser", Kind: "naive"},
			{ID: "rls", Label: "Bật RLS, app dùng role thường", Kind: "solution"},
		},
		Run: runLeak,
	}, lessonFS, "lesson/leak"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "39", ID: "pool", Order: 2, Badge: "RLS và connection pool",
		Title:       "Connection còn nhớ khách trước",
		Description: "RLS cần biết đang phục vụ ai. Thông tin đó nằm trên connection, mà connection thì dùng lại.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "requests", Label: "Số request", Default: 300, Min: 30, Max: 3000},
			{Key: "forget_every", Label: "Cứ mấy request thì quên khai báo khách", Default: 10, Min: 2, Max: 30},
		},
		Variants: []lab.Variant{
			{ID: "set-session", Label: "SET cho cả phiên", Kind: "naive"},
			{ID: "set-local", Label: "SET LOCAL trong transaction", Kind: "solution"},
		},
		Run: runPool,
	}, lessonFS, "lesson/pool"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "39", ID: "index", Order: 3, Badge: "Khách nhỏ chịu thiệt",
		Title:       "Khách lớn nhanh, khách nhỏ chậm",
		Description: "Cùng một câu query \"20 đơn mới nhất\". Khách có ít đơn lại phải chờ lâu hơn khách có hàng trăm nghìn đơn.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Tổng số đơn", Default: 300000, Min: 50000, Max: 2000000},
		},
		Variants: []lab.Variant{
			{ID: "by-time", Label: "Index (created_at)", Kind: "naive"},
			{ID: "tenant-first", Label: "Index (tenant_id, created_at)", Kind: "solution"},
		},
		Run: runIndex,
	}, lessonFS, "lesson/index"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

const appRole = "lab39_app"

// setup dựng bảng orders có RLS và role cho app. Role là của cả server chứ không thuộc schema, nên phải tự xóa khi xong.
func setup(ctx context.Context, conns int32, tenants, orders int, rls bool) (*pgxpool.Pool, func(), error) {
	pool, drop, err := labdb.Sandbox(ctx, "39", conns, nil)
	if err != nil {
		return nil, nil, err
	}
	dropRole := fmt.Sprintf(`
		DO $$ BEGIN
			IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '%[1]s') THEN
				DROP OWNED BY %[1]s;
				DROP ROLE %[1]s;
			END IF;
		END $$`, appRole)
	cleanup := func() {
		c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_, _ = pool.Exec(c, `RESET ROLE`)
		_, _ = pool.Exec(c, dropRole)
		drop()
	}
	sql := dropRole + fmt.Sprintf(`;
		CREATE TABLE orders (id bigserial PRIMARY KEY, tenant_id int NOT NULL, total int NOT NULL);
		INSERT INTO orders (tenant_id, total) SELECT t, 1000 * t FROM generate_series(1, %d) t, generate_series(1, %d);
		CREATE ROLE %s NOLOGIN;
		GRANT USAGE ON SCHEMA lab_39 TO %[3]s;
		GRANT SELECT ON orders TO %[3]s;`, tenants, orders, appRole)
	if rls {
		// Chưa khai báo khách thì current_setting trả rỗng, NULLIF biến thành NULL, và không dòng nào khớp.
		sql += `
		ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
		CREATE POLICY tenant_only ON orders
			USING (tenant_id = NULLIF(current_setting('app.tenant', true), '')::int);`
	}
	if _, err := pool.Exec(ctx, sql); err != nil {
		cleanup()
		return nil, nil, err
	}
	return pool, cleanup, nil
}

// ---------- bài 1 ----------

func runLeak(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := setup(ctx, 2, p["tenants"], p["orders"], variant != "where")
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	const me = 1
	queries := []struct{ name, sql string }{
		{"Danh sách đơn", `SELECT tenant_id FROM orders WHERE tenant_id = 1`},
		{"Đơn mới nhất", `SELECT tenant_id FROM orders WHERE tenant_id = 1 ORDER BY id DESC LIMIT 5`},
		{"Đơn lớn hơn 500", `SELECT tenant_id FROM orders WHERE tenant_id = 1 AND total > 500`},
		{"Đơn theo mã", `SELECT tenant_id FROM orders WHERE tenant_id = 1 AND id = 1`},
		{"Xuất Excel (quên lọc)", `SELECT tenant_id FROM orders`},
	}
	leaked, own := 0, 0
	for _, q := range queries {
		var got []int
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if variant == "rls" {
				if _, err := tx.Exec(ctx, `SET LOCAL ROLE `+appRole); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant', $1, true)`, strconv.Itoa(me)); err != nil {
				return err
			}
			rows, err := tx.Query(ctx, q.sql)
			if err != nil {
				return err
			}
			got, err = pgx.CollectRows(rows, pgx.RowTo[int])
			return err
		})
		if err != nil {
			return lab.Result{}, err
		}
		others := 0
		for _, t := range got {
			if t != me {
				others++
			} else {
				own++
			}
		}
		leaked += others
		if others > 0 {
			em.Warnf("%s: %d dòng, trong đó %d dòng của khách khác", q.name, len(got), others)
		} else {
			em.Logf("%s: %d dòng, đều của mình", q.name, len(got))
		}
	}
	if own == 0 {
		return lab.Result{}, fmt.Errorf("không đọc được dòng nào của chính mình")
	}
	good := leaked == 0
	summary := "Đúng: câu quên WHERE cũng chỉ trả về đơn của chính khách đó."
	if !good {
		summary = fmt.Sprintf("Sai: khách số 1 tải về được %d đơn của người khác.", leaked)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "leaked", Label: "Dòng của khách khác bị lộ", Value: float64(leaked), Bad: !good},
		{Key: "own", Label: "Dòng của mình đọc được", Value: float64(own)},
	}}, nil
}

// ---------- bài 2 ----------

func runPool(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const tenants = 10
	pool, cleanup, err := setup(ctx, 1, tenants, 5, true) // một connection, để chắc chắn được dùng lại
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()

	// serve đọc đơn cho một request, trả về id các khách hàng xuất hiện trong kết quả.
	const query = `SELECT DISTINCT tenant_id FROM orders`
	collect := func(rows pgx.Rows, err error) ([]int, error) {
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[int])
	}
	serve := func(tenant int, forget bool) (got []int, err error) {
		if variant == "set-session" {
			c, err := pool.Acquire(ctx)
			if err != nil {
				return nil, err
			}
			defer c.Release()
			if _, err := c.Exec(ctx, `SET ROLE `+appRole); err != nil {
				return nil, err
			}
			if !forget {
				if _, err := c.Exec(ctx, `SELECT set_config('app.tenant', $1, false)`, strconv.Itoa(tenant)); err != nil {
					return nil, err
				}
			}
			return collect(c.Query(ctx, query))
		}
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SET LOCAL ROLE `+appRole); err != nil {
				return err
			}
			if !forget {
				if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant', $1, true)`, strconv.Itoa(tenant)); err != nil {
					return err
				}
			}
			got, err = collect(tx.Query(ctx, query))
			return err
		})
		return got, err
	}

	leaks, empty, right := 0, 0, 0
	for i := 1; i <= p["requests"]; i++ {
		tenant, forget := 1+i%tenants, i%p["forget_every"] == 0
		got, err := serve(tenant, forget)
		if err != nil {
			return lab.Result{}, err
		}
		switch {
		case len(got) == 0:
			empty++
		case len(got) == 1 && got[0] == tenant:
			right++
		default:
			if leaks++; leaks == 1 {
				em.Warnf("request %d của khách %d quên khai báo, nhận được đơn của khách %v", i, tenant, got)
			}
		}
	}
	em.Logf("%d request đúng, %d request không thấy gì, %d request thấy đơn của người khác", right, empty, leaks)
	good := leaks == 0
	summary := fmt.Sprintf("Đúng: %d request quên khai báo chỉ nhận danh sách rỗng, không lộ gì.", empty)
	if !good {
		summary = fmt.Sprintf("Sai: %d request thấy đơn của khách trước đó trên cùng connection.", leaks)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "leaks", Label: "Request thấy đơn người khác", Value: float64(leaks), Bad: !good},
		{Key: "empty", Label: "Request nhận danh sách rỗng", Value: float64(empty)},
		{Key: "right", Label: "Request đúng", Value: float64(right)},
	}}, nil
}

// ---------- bài 3 ----------

var buffersRe = regexp.MustCompile(`shared(?: hit=(\d+))?(?: read=(\d+))?`)

// pages trả số trang mà câu query phải đọc.
func pages(ctx context.Context, pool *pgxpool.Pool, sql string) (int, error) {
	rows, err := pool.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, SUMMARY OFF) "+sql)
	if err != nil {
		return 0, err
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	for _, l := range lines { // dòng Buffers đầu tiên là của nút ngoài cùng, đã gồm mọi nút con
		if m := buffersRe.FindStringSubmatch(l); strings.Contains(l, "Buffers:") && m != nil {
			hit, _ := strconv.Atoi(m[1])
			read, _ := strconv.Atoi(m[2])
			return hit + read, nil
		}
	}
	return 0, fmt.Errorf("không thấy dòng Buffers trong EXPLAIN")
}

func runIndex(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "39", 2, func(cfg *pgxpool.Config) {
		cfg.ConnConfig.RuntimeParams["max_parallel_workers_per_gather"] = "0" // số trang và thời gian dễ so hơn
	})
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	index := "created_at"
	if variant == "tenant-first" {
		index = "tenant_id, created_at"
	}
	// Khách 1 có gần hết số đơn. Khách 2 chỉ có 10 đơn, từ lâu rồi.
	n := p["rows"]
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE orders (id int PRIMARY KEY, tenant_id int NOT NULL, created_at timestamptz NOT NULL, note text NOT NULL);
		INSERT INTO orders SELECT i, CASE WHEN i <= 10 THEN 2 ELSE 1 END,
			timestamptz '2025-01-01' + i * interval '1 minute', repeat('x', 60) FROM generate_series(1, %d) i;
		CREATE INDEX orders_idx ON orders (%s)`, n, index)); err != nil {
		return lab.Result{}, err
	}
	if _, err := pool.Exec(ctx, `VACUUM ANALYZE orders`); err != nil {
		return lab.Result{}, err
	}
	var read [3]int
	var took [3]time.Duration
	for t := 1; t <= 2; t++ {
		q := fmt.Sprintf(`SELECT id, created_at, note FROM orders WHERE tenant_id = %d ORDER BY created_at DESC LIMIT 20`, t)
		if read[t], err = pages(ctx, pool, q); err != nil {
			return lab.Result{}, err
		}
		start := time.Now()
		if _, err := pool.Exec(ctx, q); err != nil {
			return lab.Result{}, err
		}
		took[t] = time.Since(start)
	}
	em.Logf("Khách lớn (%d đơn): đọc %d trang, %.1f ms", n-10, read[1], ms(took[1]))
	em.Logf("Khách nhỏ (10 đơn): đọc %d trang, %.1f ms", read[2], ms(took[2]))
	good := read[1] <= 50 && read[2] <= 50
	summary := "Đúng: khách nào cũng chỉ đọc vài trang."
	if !good {
		summary = fmt.Sprintf("Sai: khách nhỏ phải đọc %d trang, khách lớn chỉ %d.", read[2], read[1])
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "big_pages", Label: "Khách lớn: trang phải đọc", Value: float64(read[1]), Bad: read[1] > 50},
		{Key: "small_pages", Label: "Khách nhỏ: trang phải đọc", Value: float64(read[2]), Bad: read[2] > 50},
		{Key: "small_ms", Label: "Khách nhỏ: thời gian", Value: ms(took[2]), Unit: "ms", Bad: read[2] > 50},
	}}, nil
}

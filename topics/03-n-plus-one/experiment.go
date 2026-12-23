// Package nplusone: chủ đề 03. Một query lấy danh sách, rồi mỗi dòng lại thêm một query.
package nplusone

import (
	"context"
	"embed"
	"fmt"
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
		Topic: "03", ID: "n-plus-one", Order: 1, Badge: "Cơ bản",
		Title:       "Danh sách đơn hàng kèm sản phẩm",
		Description: "Trang danh sách N đơn, mỗi đơn cần thêm các sản phẩm bên trong.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "orders", Label: "Số đơn trên một trang", Default: 100, Min: 2, Max: 1000},
			{Key: "items", Label: "Số sản phẩm mỗi đơn", Default: 5, Min: 1, Max: 50},
			{Key: "rtt_ms", Label: "Độ trễ mạng tới DB (ms)", Help: "Giả lập app và DB ở hai máy. Trên localhost gần như bằng 0 nên khó thấy vấn đề", Default: 1, Min: 0, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "loop", Label: "Query trong vòng lặp", Kind: "naive"},
			{ID: "any", Label: "Gom ID, dùng = ANY($1)", Kind: "solution"},
			{ID: "join", Label: "JOIN một lần", Kind: "solution"},
			{ID: "pipeline", Label: "Gửi N query trong một lượt (pgx.Batch)", Kind: "solution"},
		},
		Run: runNPlusOne,
	}, lessonFS, "lesson/n-plus-one"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "03", ID: "join-explosion", Order: 2, Badge: "Điểm yếu của JOIN",
		Title:       "JOIN hai bảng con làm sai tổng tiền",
		Description: "Mỗi đơn có nhiều sản phẩm và nhiều lần thanh toán. JOIN cả hai rồi SUM.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "orders", Label: "Số đơn", Default: 100, Min: 1, Max: 1000},
			{Key: "items", Label: "Số sản phẩm mỗi đơn", Default: 5, Min: 2, Max: 50},
			{Key: "payments", Label: "Số lần thanh toán mỗi đơn", Default: 3, Min: 2, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "double-join", Label: "JOIN cả hai rồi SUM", Kind: "naive"},
			{ID: "pre-aggregate", Label: "Cộng từng bảng trước rồi mới JOIN", Kind: "solution"},
			{ID: "two-queries", Label: "Hai query riêng, ghép trong Go", Kind: "solution"},
		},
		Run: runExplosion,
	}, lessonFS, "lesson/join-explosion"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// counter là pgx tracer đếm query và lượt đi về mạng. Trong test thật, đây là cách bắt N+1:
// gắn tracer vào pool rồi kiểm tra số query không tăng theo số dòng.
type counter struct {
	queries, trips atomic.Int64
	rtt            time.Duration
}

func (c *counter) trip() {
	c.trips.Add(1)
	time.Sleep(c.rtt)
}

func (c *counter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.queries.Add(1)
	c.trip()
	return ctx
}
func (c *counter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (c *counter) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	c.trip()
	return ctx
}
func (c *counter) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {
	c.queries.Add(1)
}
func (c *counter) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData) {}

const schema = `
	CREATE TABLE orders (id int PRIMARY KEY, customer text NOT NULL);
	CREATE TABLE items (id serial PRIMARY KEY, order_id int NOT NULL REFERENCES orders, name text NOT NULL, price int NOT NULL);
	CREATE INDEX ON items (order_id);
	CREATE TABLE payments (id serial PRIMARY KEY, order_id int NOT NULL REFERENCES orders, amount int NOT NULL);
	CREATE INDEX ON payments (order_id);`

func seed(ctx context.Context, pool *pgxpool.Pool, orders, items, payments int) error {
	if _, err := pool.Exec(ctx, schema); err != nil {
		return err
	}
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO orders SELECT o, 'khách ' || o FROM generate_series(1, $1::int) o`, []any{orders}},
		{`INSERT INTO items (order_id, name, price) SELECT o, 'sản phẩm ' || i, 10 FROM generate_series(1, $1::int) o, generate_series(1, $2::int) i`, []any{orders, items}},
		{`INSERT INTO payments (order_id, amount) SELECT o, 7 FROM generate_series(1, $1::int) o, generate_series(1, $2::int) i`, []any{orders, payments}},
	} {
		if _, err := pool.Exec(ctx, q.sql, q.args...); err != nil {
			return err
		}
	}
	_, err := pool.Exec(ctx, `ANALYZE orders, items, payments`)
	return err
}

// ---------- bài 1 ----------

type order struct {
	ID       int
	Customer string
	Items    []string
}

func runNPlusOne(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	c := &counter{}
	pool, cleanup, err := labdb.Sandbox(ctx, "03", 2, func(cfg *pgxpool.Config) { cfg.ConnConfig.Tracer = c })
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if err := seed(ctx, pool, p["orders"], p["items"], 0); err != nil {
		return lab.Result{}, err
	}
	// Chạy một lần trước để pgx chuẩn bị sẵn statement, lần đo chỉ tính chính các query.
	if _, err := load(ctx, pool, variant); err != nil {
		return lab.Result{}, err
	}
	c.queries.Store(0)
	c.trips.Store(0)
	c.rtt = time.Duration(p["rtt_ms"]) * time.Millisecond

	start := time.Now()
	orders, err := load(ctx, pool, variant)
	if err != nil {
		return lab.Result{}, err
	}
	elapsed := time.Since(start)

	got := 0
	for _, o := range orders {
		got += len(o.Items)
	}
	if len(orders) != p["orders"] || got != p["orders"]*p["items"] {
		return lab.Result{}, fmt.Errorf("dữ liệu sai: %d đơn, %d sản phẩm", len(orders), got)
	}
	queries, trips := c.queries.Load(), c.trips.Load()
	em.Logf("%d đơn, %d sản phẩm: %d query, %d lượt đi về, %.1f ms", len(orders), got, queries, trips, ms(elapsed))

	ok := trips <= 2
	summary := fmt.Sprintf("Đúng: %d lượt đi về, không tăng theo số đơn.", trips)
	if !ok {
		summary = fmt.Sprintf("Sai: %d lượt đi về cho %d đơn, thêm đơn là thêm query.", trips, len(orders))
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "queries", Label: "Số query", Value: float64(queries), Bad: !ok},
		{Key: "trips", Label: "Lượt đi về tới DB", Value: float64(trips), Bad: !ok},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms", Bad: !ok},
	}}, nil
}

func listOrders(ctx context.Context, pool *pgxpool.Pool) ([]order, error) {
	rows, err := pool.Query(ctx, `SELECT id, customer FROM orders ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (order, error) {
		var o order
		return o, r.Scan(&o.ID, &o.Customer)
	})
}

const itemsOfOne = `SELECT name FROM items WHERE order_id = $1 ORDER BY id`

func load(ctx context.Context, pool *pgxpool.Pool, variant string) ([]order, error) {
	if variant == "join" {
		return loadJoin(ctx, pool)
	}
	orders, err := listOrders(ctx, pool)
	if err != nil {
		return nil, err
	}

	switch variant {
	case "loop":
		for i := range orders {
			rows, err := pool.Query(ctx, itemsOfOne, orders[i].ID)
			if err != nil {
				return nil, err
			}
			if orders[i].Items, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
				return nil, err
			}
		}

	case "any":
		ids := make([]int, len(orders))
		at := make(map[int]*order, len(orders))
		for i := range orders {
			ids[i] = orders[i].ID
			at[orders[i].ID] = &orders[i]
		}
		rows, err := pool.Query(ctx, `SELECT order_id, name FROM items WHERE order_id = ANY($1) ORDER BY id`, ids)
		if err != nil {
			return nil, err
		}
		var (
			id   int
			name string
		)
		if _, err := pgx.ForEachRow(rows, []any{&id, &name}, func() error {
			at[id].Items = append(at[id].Items, name)
			return nil
		}); err != nil {
			return nil, err
		}

	case "pipeline":
		var b pgx.Batch
		for _, o := range orders {
			b.Queue(itemsOfOne, o.ID)
		}
		res := pool.SendBatch(ctx, &b)
		defer res.Close()
		for i := range orders {
			rows, err := res.Query()
			if err != nil {
				return nil, err
			}
			if orders[i].Items, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
				return nil, err
			}
		}
		return orders, res.Close()
	}
	return orders, nil
}

func loadJoin(ctx context.Context, pool *pgxpool.Pool) ([]order, error) {
	// LEFT JOIN để đơn không có sản phẩm vẫn hiện, khi đó name là NULL.
	rows, err := pool.Query(ctx, `
		SELECT o.id, o.customer, i.name
		FROM orders o LEFT JOIN items i ON i.order_id = o.id
		ORDER BY o.id, i.id`)
	if err != nil {
		return nil, err
	}
	var (
		out      []order
		id       int
		customer string
		name     *string
	)
	_, err = pgx.ForEachRow(rows, []any{&id, &customer, &name}, func() error {
		if len(out) == 0 || out[len(out)-1].ID != id { // sang đơn mới
			out = append(out, order{ID: id, Customer: customer})
		}
		if name != nil {
			last := &out[len(out)-1]
			last.Items = append(last.Items, *name)
		}
		return nil
	})
	return out, err
}

// ---------- bài 2 ----------

func runExplosion(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "03", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if err := seed(ctx, pool, p["orders"], p["items"], p["payments"]); err != nil {
		return lab.Result{}, err
	}
	wantItems := int64(p["orders"] * p["items"] * 10)
	wantPaid := int64(p["orders"] * p["payments"] * 7)

	var items, paid, joined int64
	start := time.Now()
	switch variant {
	case "double-join":
		err = pool.QueryRow(ctx, `
			SELECT sum(i.price), sum(p.amount), count(*)
			FROM orders o
			JOIN items i ON i.order_id = o.id
			JOIN payments p ON p.order_id = o.id`).Scan(&items, &paid, &joined)
	case "pre-aggregate":
		err = pool.QueryRow(ctx, `
			SELECT sum(i.total), sum(p.total), count(*)
			FROM orders o
			JOIN (SELECT order_id, sum(price)  AS total FROM items    GROUP BY order_id) i ON i.order_id = o.id
			JOIN (SELECT order_id, sum(amount) AS total FROM payments GROUP BY order_id) p ON p.order_id = o.id`).Scan(&items, &paid, &joined)
	default: // two-queries
		if err = pool.QueryRow(ctx, `SELECT sum(price), count(*) FROM items`).Scan(&items, &joined); err == nil {
			var n int64
			err = pool.QueryRow(ctx, `SELECT sum(amount), count(*) FROM payments`).Scan(&paid, &n)
			joined += n
		}
	}
	if err != nil {
		return lab.Result{}, err
	}
	elapsed := time.Since(start)
	em.Logf("Tiền hàng: %d (đúng là %d). Đã thanh toán: %d (đúng là %d). Số dòng sau JOIN: %d", items, wantItems, paid, wantPaid, joined)

	ok := items == wantItems && paid == wantPaid
	summary := "Đúng: cả hai tổng đều khớp."
	if !ok {
		summary = fmt.Sprintf("Sai: tiền hàng bị nhân %d lần, tiền thanh toán bị nhân %d lần.", items/wantItems, paid/wantPaid)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "items", Label: "Tổng tiền hàng", Value: float64(items), Bad: items != wantItems},
		{Key: "want_items", Label: "Tiền hàng đúng", Value: float64(wantItems)},
		{Key: "paid", Label: "Tổng đã thanh toán", Value: float64(paid), Bad: paid != wantPaid},
		{Key: "want_paid", Label: "Thanh toán đúng", Value: float64(wantPaid)},
		{Key: "rows", Label: "Số dòng DB phải ghép", Value: float64(joined)},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

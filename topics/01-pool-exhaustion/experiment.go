// Package poolexhaustion: chủ đề 01. Connection pool cạn làm cả service treo dù DB đang rảnh.
package poolexhaustion

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "01", ID: "hold-during-io", Order: 1, Badge: "Cơ bản",
		Title:       "Giữ connection trong lúc gọi API ngoài",
		Description: "Nhiều request cùng lúc, pool nhỏ, mỗi request vừa đụng DB vừa gọi một API chậm.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "requests", Label: "Số request cùng lúc", Default: 60, Min: 1, Max: 500},
			{Key: "pool", Label: "Số connection trong pool", Default: 5, Min: 1, Max: 20},
			{Key: "io_ms", Label: "API ngoài mất (ms)", Default: 100, Min: 1, Max: 1000},
			{Key: "timeout_ms", Label: "Timeout mỗi request (ms)", Default: 500, Min: 50, Max: 10000},
		},
		Variants: []lab.Variant{
			{ID: "hold", Label: "Mở transaction rồi gọi API", Kind: "naive"},
			{ID: "bigger-pool", Label: "Tăng pool lên 4 lần", Kind: "solution", Help: "Chữa triệu chứng: đẩy giới hạn ra xa hơn"},
			{ID: "release-early", Label: "Gọi API xong mới mượn connection", Kind: "solution"},
		},
		Run: runHold,
	}, lessonFS, "lesson/hold-during-io"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "01", ID: "nested-acquire", Order: 2, Badge: "Pool tự khóa chính nó",
		Title:       "Mượn connection thứ hai khi đang giữ một cái",
		Description: "Mỗi request mở transaction, rồi gọi một hàm khác cũng mượn connection từ cùng pool.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "requests", Label: "Số request cùng lúc", Default: 10, Min: 1, Max: 200},
			{Key: "pool", Label: "Số connection trong pool", Default: 5, Min: 2, Max: 20},
			{Key: "timeout_ms", Label: "Timeout mỗi request (ms)", Default: 1000, Min: 100, Max: 10000},
		},
		Variants: []lab.Variant{
			{ID: "nested", Label: "Hàm con tự mượn connection", Kind: "naive"},
			{ID: "pass-tx", Label: "Truyền tx xuống hàm con", Kind: "solution"},
			{ID: "limit", Label: "Giới hạn số request vào DB", Kind: "solution"},
		},
		Run: runNested,
	}, lessonFS, "lesson/nested-acquire"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "01", ID: "idle-conns", Order: 3, Badge: "Tune pool",
		Title:       "MaxIdleConns mặc định làm mở lại connection liên tục",
		Description: "database/sql mặc định chỉ giữ 2 connection rảnh. Tải theo đợt sẽ đóng rồi mở lại liên tục.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "max_open", Label: "MaxOpenConns", Default: 10, Min: 3, Max: 30},
			{Key: "bursts", Label: "Số đợt tải", Default: 20, Min: 2, Max: 200},
		},
		Variants: []lab.Variant{
			{ID: "default-idle", Label: "MaxIdleConns mặc định (2)", Kind: "naive"},
			{ID: "idle-equals-open", Label: "MaxIdleConns = MaxOpenConns", Kind: "solution"},
		},
		Run: runIdle,
	}, lessonFS, "lesson/idle-conns"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func percentile(ds []time.Duration, q float64) float64 {
	if len(ds) == 0 {
		return 0
	}
	slices.Sort(ds)
	return ms(ds[int(q*float64(len(ds)-1))])
}

// fire bắn n request cùng lúc, mỗi request có timeout riêng, trả độ trễ và số lỗi.
func fire(ctx context.Context, n int, timeout time.Duration, h func(context.Context) error) (lat []time.Duration, failed int, firstErr error) {
	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)
	for range n {
		wg.Go(func() {
			rctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			start := time.Now()
			err := h(rctx)
			d := time.Since(start)
			mu.Lock()
			defer mu.Unlock()
			lat = append(lat, d)
			if err != nil {
				failed++
				if firstErr == nil {
					firstErr = err
				}
			}
		})
	}
	wg.Wait()
	return lat, failed, firstErr
}

// ---------- bài 1 ----------

const (
	readUser   = `SELECT email FROM users WHERE id = 1`
	writeOrder = `INSERT INTO orders (user_id) VALUES (1)`
)

func runHold(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	size := p["pool"]
	if variant == "bigger-pool" {
		size *= 4
	}
	pool, cleanup, err := labdb.Sandbox(ctx, "01", int32(size), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `
		CREATE TABLE users (id int PRIMARY KEY, email text NOT NULL);
		INSERT INTO users VALUES (1, 'a@example.com');
		CREATE TABLE orders (id bigserial PRIMARY KEY, user_id int NOT NULL)`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, size); err != nil {
		return lab.Result{}, err
	}

	callAPI := func(ctx context.Context) error { // không đụng DB
		select {
		case <-time.After(time.Duration(p["io_ms"]) * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	handler := func(ctx context.Context) error {
		if variant == "release-early" {
			var email string
			if err := pool.QueryRow(ctx, readUser).Scan(&email); err != nil { // mượn rồi trả ngay
				return err
			}
			if err := callAPI(ctx); err != nil {
				return err
			}
			_, err := pool.Exec(ctx, writeOrder) // mượn lại, giữ rất ngắn
			return err
		}
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { // giữ connection từ đây...
			var email string
			if err := tx.QueryRow(ctx, readUser).Scan(&email); err != nil {
				return err
			}
			if err := callAPI(ctx); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, writeOrder)
			return err
		}) // ...tới đây
	}

	timeout := time.Duration(p["timeout_ms"]) * time.Millisecond
	em.Logf("%d request cùng lúc, pool %d connection, API ngoài %d ms, timeout %v", p["requests"], size, p["io_ms"], timeout)
	before := pool.Stat()
	start := time.Now()
	lat, failed, firstErr := fire(ctx, p["requests"], timeout, handler)
	elapsed := time.Since(start)
	st := pool.Stat()
	if firstErr != nil {
		em.Warnf("%d request lỗi, ví dụ: %v", failed, firstErr)
	}
	waits := st.EmptyAcquireCount() - before.EmptyAcquireCount()
	em.Logf("Xong sau %.0f ms, %d lần phải chờ connection", ms(elapsed), waits)
	return requestResult(p["requests"], failed, lat,
		lab.Metric{Key: "pool", Label: "Pool", Value: float64(size), Unit: "conn"},
		lab.Metric{Key: "waits", Label: "Lần phải chờ connection", Value: float64(waits)},
	), nil
}

func requestResult(n, failed int, lat []time.Duration, extra ...lab.Metric) lab.Result {
	summary := "Đúng: mọi request đều xong trong thời hạn."
	if failed > 0 {
		summary = fmt.Sprintf("Sai: %d/%d request thất bại vì chờ connection.", failed, n)
	}
	return lab.Result{OK: failed == 0, Summary: summary, Metrics: append([]lab.Metric{
		{Key: "ok", Label: "Thành công", Value: float64(n - failed)},
		{Key: "failed", Label: "Thất bại", Value: float64(failed), Bad: failed > 0},
		{Key: "p50", Label: "Độ trễ p50", Value: percentile(lat, 0.5), Unit: "ms"},
		{Key: "p99", Label: "Độ trễ p99", Value: percentile(lat, 0.99), Unit: "ms"},
	}, extra...)}
}

// ---------- bài 2 ----------

func runNested(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	size := p["pool"]
	pool, cleanup, err := labdb.Sandbox(ctx, "01", int32(size), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if err := labdb.Warm(ctx, pool, size); err != nil {
		return lab.Result{}, err
	}

	type querier interface {
		QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	}
	loadPrice := func(ctx context.Context, q querier) error { // hàm con, nằm ở package khác trong code thật
		var one int
		return q.QueryRow(ctx, `SELECT 1`).Scan(&one)
	}

	// "limit": mỗi request cần tối đa 2 connection, nên chỉ cho size-1 request vào cùng lúc.
	// Khi đó luôn còn ít nhất 1 connection để ai đó đi tiếp, xong rồi trả lại.
	gate := make(chan struct{}, size-1)

	handler := func(ctx context.Context) error {
		if variant == "limit" {
			select {
			case gate <- struct{}{}:
				defer func() { <-gate }()
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT pg_sleep(0.02)`); err != nil { // việc thật trong transaction
				return err
			}
			if variant == "pass-tx" {
				return loadPrice(ctx, tx)
			}
			return loadPrice(ctx, pool) // mượn thêm connection thứ hai
		})
	}

	timeout := time.Duration(p["timeout_ms"]) * time.Millisecond
	em.Logf("%d request, pool %d. Mỗi request giữ 1 connection rồi cần thêm 1", p["requests"], size)
	stop := make(chan struct{})
	go func() { // chụp trạng thái giữa chừng để thấy DB đang rảnh trong khi app treo
		select {
		case <-time.After(timeout / 2):
			s := pool.Stat()
			if s.AcquiredConns() == s.MaxConns() {
				em.Warnf("Giữa chừng: %d/%d connection đang bị giữ, không ai chạy query nào, mọi người chờ nhau", s.AcquiredConns(), s.MaxConns())
			}
		case <-stop:
		}
	}()
	lat, failed, firstErr := fire(ctx, p["requests"], timeout, handler)
	close(stop)
	if firstErr != nil {
		em.Warnf("%d request lỗi, ví dụ: %v", failed, firstErr)
		if errors.Is(firstErr, context.DeadlineExceeded) {
			em.Warn("Không có timeout thì các request này treo vĩnh viễn")
		}
	}
	return requestResult(p["requests"], failed, lat), nil
}

// ---------- bài 3 ----------

func runIdle(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	cfg, err := pgx.ParseConfig(labdb.URL())
	if err != nil {
		return lab.Result{}, err
	}
	var opened atomic.Int64
	db := stdlib.OpenDB(*cfg, stdlib.OptionAfterConnect(func(context.Context, *pgx.Conn) error {
		opened.Add(1)
		return nil
	}))
	defer db.Close()

	maxOpen := p["max_open"]
	db.SetMaxOpenConns(maxOpen)
	if variant == "idle-equals-open" {
		db.SetMaxIdleConns(maxOpen)
	}
	em.Logf("%d đợt, mỗi đợt %d query cùng lúc", p["bursts"], maxOpen)

	start := time.Now()
	for i := range p["bursts"] {
		if err := burst(ctx, db, maxOpen); err != nil {
			return lab.Result{}, err
		}
		if i == 0 || i == p["bursts"]-1 {
			em.Logf("sau đợt %d: đã mở tổng cộng %d connection, đang giữ %d", i+1, opened.Load(), db.Stats().OpenConnections)
		}
	}
	elapsed := time.Since(start)

	n := opened.Load()
	ok := n <= int64(maxOpen)
	summary := fmt.Sprintf("Đúng: mở %d connection rồi dùng lại suốt.", n)
	if !ok {
		summary = fmt.Sprintf("Sai: phải mở %d connection, trong khi chỉ cần %d.", n, maxOpen)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "opened", Label: "Connection đã mở", Value: float64(n), Bad: !ok},
		{Key: "idle_closed", Label: "Bị đóng vì quá MaxIdleConns", Value: float64(db.Stats().MaxIdleClosed), Bad: !ok},
		{Key: "per_burst", Label: "Thời gian trung bình mỗi đợt", Value: ms(elapsed) / float64(p["bursts"]), Unit: "ms"},
	}}, nil
}

// burst chạy n query cùng lúc, mỗi query giữ connection đủ lâu để cả n connection đều bận.
func burst(ctx context.Context, db *sql.DB, n int) error {
	errs := make(chan error, n)
	for range n {
		go func() {
			_, err := db.ExecContext(ctx, `SELECT pg_sleep(0.01)`)
			errs <- err
		}()
	}
	var all error
	for range n {
		all = errors.Join(all, <-errs)
	}
	return all
}

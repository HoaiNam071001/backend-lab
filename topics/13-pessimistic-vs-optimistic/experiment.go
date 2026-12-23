// Package locking: chủ đề 13. Lock bi quan (FOR UPDATE) và lạc quan (cột version).
package locking

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"math/rand/v2"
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
		Topic: "13", ID: "stock", Order: 1, Badge: "Cơ bản",
		Title:       "Trừ kho khi nhiều người cùng mua",
		Description: "Đọc tồn kho, tính trong code rồi ghi lại. Chỉnh số sản phẩm để thấy tranh chấp cao và thấp.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "workers", Label: "Số người mua cùng lúc", Default: 20, Min: 2, Max: 50},
			{Key: "orders", Label: "Số đơn mỗi người", Default: 20, Min: 1, Max: 500},
			{Key: "products", Label: "Số sản phẩm", Help: "1 = mọi người tranh một dòng, 1000 = hiếm khi đụng nhau", Default: 1, Min: 1, Max: 10000},
			{Key: "think_ms", Label: "Xử lý giữa lúc đọc và lúc ghi (ms)", Default: 2, Min: 0, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "read-write", Label: "Đọc rồi ghi, không khóa", Kind: "naive"},
			{ID: "for-update", Label: "Bi quan: SELECT ... FOR UPDATE", Kind: "solution"},
			{ID: "version", Label: "Lạc quan: cột version", Kind: "solution"},
			{ID: "atomic-sql", Label: "Một câu UPDATE có điều kiện", Kind: "solution"},
		},
		Run: runStock,
	}, lessonFS, "lesson/stock"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "13", ID: "edit-form", Order: 2, Badge: "Người dùng nghĩ lâu",
		Title:       "Hai người cùng sửa một bài viết",
		Description: "Lan sửa tiêu đề, Minh sửa nội dung, cả hai mở form gần như cùng lúc.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "think_ms", Label: "Thời gian ngồi sửa (ms)", Help: "Ngoài đời là vài phút", Default: 600, Min: 200, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "last-write-wins", Label: "Lưu đè cả form", Kind: "naive"},
			{ID: "lock-while-editing", Label: "FOR UPDATE suốt lúc sửa", Kind: "naive"},
			{ID: "version", Label: "Version, đụng nhau thì báo 409", Kind: "solution"},
			{ID: "patch", Label: "Chỉ ghi cột đã sửa", Kind: "solution"},
		},
		Run: runEdit,
	}, lessonFS, "lesson/edit-form"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- bài 1 ----------

const stockEach = 1_000_000 // đủ nhiều để không hết hàng

func runStock(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers, orders, products := p["workers"], p["orders"], p["products"]
	pool, cleanup, err := labdb.Sandbox(ctx, "13", int32(workers), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE products (id int PRIMARY KEY, stock int NOT NULL, version int NOT NULL DEFAULT 1);
		INSERT INTO products (id, stock) SELECT i, %d FROM generate_series(1, %d) i;
		ANALYZE products`, stockEach, products)); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, workers); err != nil {
		return lab.Result{}, err
	}

	think := func() { time.Sleep(time.Duration(p["think_ms"]) * time.Millisecond) }
	var retries atomic.Int64
	em.Logf("%d người × %d đơn trên %d sản phẩm", workers, orders, products)

	start := time.Now()
	errs := make(chan error, workers)
	for range workers {
		go func() {
			errs <- func() error {
				for range orders {
					if err := buy(ctx, pool, variant, 1+rand.IntN(products), think, &retries); err != nil {
						return err
					}
				}
				return nil
			}()
		}()
	}
	var all error
	for range workers {
		all = errors.Join(all, <-errs)
	}
	if all != nil {
		return lab.Result{}, all
	}
	elapsed := time.Since(start)

	var left int64
	if err := pool.QueryRow(ctx, `SELECT sum(stock) FROM products`).Scan(&left); err != nil {
		return lab.Result{}, err
	}
	sold := int64(workers * orders)
	deducted := int64(products)*stockEach - left
	em.Logf("Bán %d, kho trừ %d, phải thử lại %d lần, %.0f ms", sold, deducted, retries.Load(), ms(elapsed))

	ok := sold == deducted
	summary := "Đúng: kho trừ đúng bằng số đã bán."
	if !ok {
		summary = fmt.Sprintf("Sai: bán %d nhưng kho chỉ trừ %d, bán khống %d.", sold, deducted, sold-deducted)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "sold", Label: "Đã bán", Value: float64(sold)},
		{Key: "deducted", Label: "Kho đã trừ", Value: float64(deducted), Bad: !ok},
		{Key: "retries", Label: "Lần phải thử lại", Value: float64(retries.Load())},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
		{Key: "ops", Label: "Thông lượng", Value: float64(sold) / elapsed.Seconds(), Unit: "đơn/s"},
	}}, nil
}

var errSoldOut = errors.New("hết hàng")

func buy(ctx context.Context, pool *pgxpool.Pool, variant string, id int, think func(), retries *atomic.Int64) error {
	var stock, version int
	switch variant {
	case "read-write":
		if err := pool.QueryRow(ctx, `SELECT stock FROM products WHERE id = $1`, id).Scan(&stock); err != nil {
			return err
		}
		if stock <= 0 {
			return errSoldOut
		}
		think()
		_, err := pool.Exec(ctx, `UPDATE products SET stock = $2 WHERE id = $1`, id, stock-1)
		return err

	case "for-update":
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `SELECT stock FROM products WHERE id = $1 FOR UPDATE`, id).Scan(&stock); err != nil {
				return err
			}
			if stock <= 0 {
				return errSoldOut
			}
			think()
			_, err := tx.Exec(ctx, `UPDATE products SET stock = $2 WHERE id = $1`, id, stock-1)
			return err
		})

	case "version":
		for {
			if err := pool.QueryRow(ctx, `SELECT stock, version FROM products WHERE id = $1`, id).Scan(&stock, &version); err != nil {
				return err
			}
			if stock <= 0 {
				return errSoldOut
			}
			think()
			tag, err := pool.Exec(ctx, `
				UPDATE products SET stock = $2, version = version + 1
				WHERE id = $1 AND version = $3`, id, stock-1, version)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				return nil
			}
			retries.Add(1) // có người ghi trước: đọc lại từ đầu
		}

	default: // atomic-sql
		think()
		tag, err := pool.Exec(ctx, `UPDATE products SET stock = stock - 1 WHERE id = $1 AND stock > 0`, id)
		if err == nil && tag.RowsAffected() == 0 {
			return errSoldOut
		}
		return err
	}
}

// ---------- bài 2 ----------

type article struct {
	title, body string
	version     int
}

func runEdit(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "13", 4, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `
		CREATE TABLE articles (id int PRIMARY KEY, title text NOT NULL, body text NOT NULL, version int NOT NULL DEFAULT 1);
		INSERT INTO articles VALUES (1, 'tiêu đề cũ', 'nội dung cũ')`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, 2); err != nil {
		return lab.Result{}, err
	}
	think := time.Duration(p["think_ms"]) * time.Millisecond

	var conflicts atomic.Int64
	var minhWait time.Duration
	errs := make(chan error, 2)
	go func() {
		_, err := editArticle(ctx, pool, variant, "Lan", "title", "tiêu đề của Lan", think, &conflicts, em)
		errs <- err
	}()
	go func() {
		time.Sleep(50 * time.Millisecond) // Minh mở form sau Lan một chút
		var err error
		minhWait, err = editArticle(ctx, pool, variant, "Minh", "body", "nội dung của Minh", think, &conflicts, em)
		errs <- err
	}()
	if err := errors.Join(<-errs, <-errs); err != nil {
		return lab.Result{}, err
	}

	var a article
	if err := pool.QueryRow(ctx, `SELECT title, body FROM articles WHERE id = 1`).Scan(&a.title, &a.body); err != nil {
		return lab.Result{}, err
	}
	em.Logf("Kết quả cuối: %q / %q", a.title, a.body)
	lost := 0
	if a.title != "tiêu đề của Lan" {
		lost++
	}
	if a.body != "nội dung của Minh" {
		lost++
	}
	blocked := minhWait > think/2
	summary := "Đúng: cả hai sửa đổi đều còn, không ai phải chờ mở form."
	switch {
	case lost > 0:
		summary = "Sai: sửa đổi của Lan biến mất mà không ai được báo."
	case blocked:
		summary = fmt.Sprintf("Không mất dữ liệu, nhưng Minh phải chờ %.0f ms chỉ để mở form.", ms(minhWait))
	}
	return lab.Result{OK: lost == 0 && !blocked, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Sửa đổi bị mất", Value: float64(lost), Bad: lost > 0},
		{Key: "wait", Label: "Minh chờ mở form", Value: ms(minhWait), Unit: "ms", Bad: blocked},
		{Key: "conflicts", Label: "Xung đột được phát hiện", Value: float64(conflicts.Load())},
	}}, nil
}

// editArticle: mở form, ngồi sửa một trường, rồi lưu. Trả thời gian chờ mở form.
func editArticle(ctx context.Context, pool *pgxpool.Pool, variant, who, field, value string, think time.Duration, conflicts *atomic.Int64, em *lab.Emitter) (time.Duration, error) {
	const (
		open = `SELECT title, body, version FROM articles WHERE id = 1`
		save = `UPDATE articles SET title = $1, body = $2, version = version + 1 WHERE id = 1`
	)
	var a article
	edit := func() {
		if field == "title" {
			a.title = value
		} else {
			a.body = value
		}
	}
	start := time.Now()

	if variant == "lock-while-editing" {
		var wait time.Duration
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, open+` FOR UPDATE`).Scan(&a.title, &a.body, &a.version); err != nil {
				return err
			}
			wait = time.Since(start)
			em.Logf("%s mở được form sau %.0f ms", who, ms(wait))
			time.Sleep(think) // transaction mở suốt lúc người dùng ngồi nghĩ
			edit()
			_, err := tx.Exec(ctx, save, a.title, a.body)
			return err
		})
		return wait, err
	}

	if err := pool.QueryRow(ctx, open).Scan(&a.title, &a.body, &a.version); err != nil {
		return 0, err
	}
	wait := time.Since(start)
	em.Logf("%s mở được form sau %.0f ms, version %d", who, ms(wait), a.version)
	time.Sleep(think)
	edit()

	switch variant {
	case "patch":
		// Tên cột lấy từ danh sách cố định trong code, không bao giờ lấy từ người dùng.
		col := map[string]string{"title": "title", "body": "body"}[field]
		_, err := pool.Exec(ctx, `UPDATE articles SET `+col+` = $1, version = version + 1 WHERE id = 1`, value)
		em.Logf("%s lưu riêng cột %s", who, col)
		return wait, err

	case "version":
		for {
			tag, err := pool.Exec(ctx, save+` AND version = $3`, a.title, a.body, a.version)
			if err != nil {
				return wait, err
			}
			if tag.RowsAffected() == 1 {
				em.Logf("%s lưu thành công", who)
				return wait, nil
			}
			conflicts.Add(1)
			em.Warnf("%s nhận 409: bài đã đổi từ version %d. Tải bản mới, áp lại phần của mình", who, a.version)
			if err := pool.QueryRow(ctx, open).Scan(&a.title, &a.body, &a.version); err != nil {
				return wait, err
			}
			edit()
		}

	default: // last-write-wins
		_, err := pool.Exec(ctx, save, a.title, a.body)
		em.Logf("%s lưu cả form: %q / %q", who, a.title, a.body)
		return wait, err
	}
}

// Package cursorpagination: chủ đề 04. OFFSET càng sâu càng chậm và lệch khi dữ liệu thay đổi.
package cursorpagination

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

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "04", ID: "deep-page", Order: 1, Badge: "Cơ bản",
		Title:       "Trang càng sâu càng chậm",
		Description: "Đọc một trang 20 bài viết, xếp theo mới nhất, ở vị trí rất sâu trong bảng.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số dòng trong bảng", Help: "10 triệu dòng mất khoảng một phút để tạo dữ liệu", Default: 300000, Min: 20000, Max: 10000000},
			{Key: "depth", Label: "Trang nằm ở vị trí (% bảng)", Default: 90, Min: 1, Max: 99},
		},
		Variants: []lab.Variant{
			{ID: "offset", Label: "LIMIT / OFFSET", Kind: "naive"},
			{ID: "cursor-or", Label: "Cursor viết bằng OR", Kind: "naive"},
			{ID: "cursor", Label: "Cursor so sánh cả cặp (created_at, id)", Kind: "solution"},
		},
		Run: runDeep,
	}, lessonFS, "lesson/deep-page"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "04", ID: "shifting", Order: 2, Badge: "Dữ liệu thay đổi",
		Title:       "Lướt trang trong lúc có bài mới",
		Description: "Người dùng lướt từng trang, giữa các trang có bài mới được đăng. Có bài nào bị lặp hay bị sót không?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số bài ban đầu", Default: 200, Min: 20, Max: 5000},
			{Key: "page", Label: "Số bài mỗi trang", Default: 20, Min: 2, Max: 100},
			{Key: "inserts", Label: "Bài mới giữa hai trang", Default: 3, Min: 1, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "offset", Label: "LIMIT / OFFSET", Kind: "naive"},
			{ID: "no-tiebreak", Label: "Cursor chỉ có created_at", Kind: "naive"},
			{ID: "cursor", Label: "Cursor (created_at, id)", Kind: "solution"},
		},
		Run: runShifting,
	}, lessonFS, "lesson/shifting"))
}

// seed tạo bảng posts. Cứ 7 bài liền nhau có cùng created_at, như khi import hàng loạt.
func seed(ctx context.Context, pool *pgxpool.Pool, rows int) error {
	for _, q := range []string{
		`CREATE TABLE posts (id bigint PRIMARY KEY, created_at timestamptz NOT NULL, title text NOT NULL)`,
		fmt.Sprintf(`INSERT INTO posts
			SELECT i, timestamptz '2026-01-01' + (i / 7) * interval '1 second', 'bài viết ' || i
			FROM generate_series(1::bigint, %d) i`, rows),
		`CREATE INDEX posts_feed ON posts (created_at DESC, id DESC)`,
		`VACUUM (ANALYZE) posts`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

type cursor struct {
	at time.Time
	id int64
}

// ---------- bài 1 ----------

func runDeep(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "04", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	start := time.Now()
	if err := seed(ctx, pool, p["rows"]); err != nil {
		return lab.Result{}, err
	}
	em.Logf("Đã tạo %d bài viết trong %.1f s", p["rows"], time.Since(start).Seconds())

	// Dòng cuối của trang trước chính là cursor. Bài xếp mới nhất trước nên id = rows - offset + 1.
	offset := p["rows"] / 100 * p["depth"]
	c := cursor{id: int64(p["rows"] - offset + 1)}
	if err := pool.QueryRow(ctx, `SELECT created_at FROM posts WHERE id = $1`, c.id).Scan(&c.at); err != nil {
		return lab.Result{}, err
	}

	query, args := deepQuery(variant, offset, c)
	pages, t, err := explain(ctx, pool, em, query, args...)
	if err != nil {
		return lab.Result{}, err
	}
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return lab.Result{}, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return lab.Result{}, err
	}
	if len(ids) == 0 || ids[0] != c.id-1 {
		return lab.Result{}, fmt.Errorf("trang trả về sai: %v, mong đợi bắt đầu từ %d", ids, c.id-1)
	}

	ok := pages <= 50
	summary := fmt.Sprintf("Đúng: đọc %d trang dữ liệu, ở sâu bao nhiêu cũng vậy.", pages)
	if !ok {
		summary = fmt.Sprintf("Sai: phải đọc %d trang dữ liệu để trả về %d bài, càng sâu càng nhiều.", pages, len(ids))
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "skip", Label: "Số bài nằm trước trang này", Value: float64(offset)},
		{Key: "pages", Label: "Trang phải đọc (8 KB)", Value: float64(pages), Bad: !ok},
		{Key: "ms", Label: "Thời gian chạy query", Value: t, Unit: "ms", Bad: !ok},
	}}, nil
}

func deepQuery(variant string, offset int, c cursor) (string, []any) {
	const order = ` ORDER BY created_at DESC, id DESC LIMIT 20`
	switch variant {
	case "cursor":
		return `SELECT id FROM posts WHERE (created_at, id) < ($1, $2)` + order, []any{c.at, c.id}
	case "cursor-or":
		return `SELECT id FROM posts WHERE created_at < $1 OR (created_at = $1 AND id < $2)` + order, []any{c.at, c.id}
	default:
		return `SELECT id FROM posts` + order + ` OFFSET $1`, []any{offset}
	}
}

// explain in kế hoạch ra log, trả số trang đã đọc và thời gian chạy.
func explain(ctx context.Context, pool *pgxpool.Pool, em *lab.Emitter, query string, args ...any) (int, float64, error) {
	rows, err := pool.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF) "+query, args...)
	if err != nil {
		return 0, 0, err
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, 0, err
	}
	em.Log("EXPLAIN (ANALYZE, BUFFERS):\n" + strings.Join(lines, "\n"))

	var raw []byte
	if err := pool.QueryRow(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+query, args...).Scan(&raw); err != nil {
		return 0, 0, err
	}
	var out []struct {
		Plan struct {
			Hit  int `json:"Shared Hit Blocks"`
			Read int `json:"Shared Read Blocks"`
		} `json:"Plan"`
		Ms float64 `json:"Execution Time"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return 0, 0, err
	}
	return out[0].Plan.Hit + out[0].Plan.Read, out[0].Ms, nil
}

// ---------- bài 2 ----------

func runShifting(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "04", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	total, page := p["rows"], p["page"]
	if err := seed(ctx, pool, total); err != nil {
		return lab.Result{}, err
	}

	seen := map[int64]int{}
	next := int64(total) // id bài mới
	var last *cursor
	pagesRead := 0
	for {
		posts, err := fetchPage(ctx, pool, variant, page, pagesRead*page, last)
		if err != nil {
			return lab.Result{}, err
		}
		if len(posts) == 0 {
			break
		}
		pagesRead++
		repeated := 0
		for _, c := range posts {
			seen[c.id]++
			if seen[c.id] > 1 {
				repeated++
			}
		}
		if repeated > 0 && pagesRead <= 4 {
			em.Warnf("trang %d: %d bài đã thấy ở trang trước", pagesRead, repeated)
		}
		last = &posts[len(posts)-1]

		// Vòng lặp luôn dừng: bài mới chỉ thêm vào đầu danh sách, và số bài thêm mỗi lượt nhỏ hơn một trang.
		for range min(p["inserts"], page-1) {
			next++
			if _, err := pool.Exec(ctx, `INSERT INTO posts VALUES ($1::bigint, timestamptz '2026-06-01' + $1::bigint * interval '1 second', 'bài mới')`, next); err != nil {
				return lab.Result{}, err
			}
		}
	}

	dup, missed := 0, 0
	for id := int64(1); id <= int64(total); id++ {
		switch n := seen[id]; {
		case n == 0:
			missed++
		case n > 1:
			dup++
		}
	}
	em.Logf("Lướt %d trang: %d bài ban đầu, %d bài bị lặp, %d bài bị sót", pagesRead, total, dup, missed)
	ok := dup == 0 && missed == 0
	summary := "Đúng: mỗi bài có từ đầu hiện đúng một lần."
	if !ok {
		summary = fmt.Sprintf("Sai: %d bài bị lặp, %d bài không bao giờ hiện ra.", dup, missed)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "pages", Label: "Số trang đã lướt", Value: float64(pagesRead)},
		{Key: "dup", Label: "Bài bị lặp", Value: float64(dup), Bad: dup > 0},
		{Key: "missed", Label: "Bài bị sót", Value: float64(missed), Bad: missed > 0},
	}}, nil
}

func fetchPage(ctx context.Context, pool *pgxpool.Pool, variant string, size, offset int, last *cursor) ([]cursor, error) {
	where, args := "", []any{size}
	switch {
	case variant == "offset":
		args = append(args, offset)
	case last == nil: // trang đầu chưa có cursor
	case variant == "no-tiebreak":
		where, args = `WHERE created_at < $2`, append(args, last.at)
	default:
		where, args = `WHERE (created_at, id) < ($2, $3)`, append(args, last.at, last.id)
	}
	q := `SELECT created_at, id FROM posts ` + where + ` ORDER BY created_at DESC, id DESC LIMIT $1`
	if variant == "offset" {
		q += ` OFFSET $2`
	}
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (cursor, error) {
		var c cursor
		return c, r.Scan(&c.at, &c.id)
	})
}

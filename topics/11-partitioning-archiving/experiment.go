// Package partitioning: chủ đề 11. Chia bảng theo tháng để xóa dữ liệu cũ trong chớp mắt, và cái giá khi query.
package partitioning

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	rows := lab.Param{Key: "rows", Label: "Tổng số dòng (12 tháng)", Default: 600000, Min: 24000, Max: 3000000}
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "11", ID: "archive", Order: 1, Badge: "Xóa dữ liệu cũ",
		Title:       "Xóa một tháng log cũ",
		Description: "Bảng log 12 tháng, chính sách chỉ giữ 11 tháng. Xóa tháng cũ nhất bằng cách nào?",
		Needs:       []string{"postgres"},
		Params:      []lab.Param{rows},
		Variants: []lab.Variant{
			{ID: "delete", Label: "Một câu DELETE lớn", Kind: "naive"},
			{ID: "delete-batches", Label: "DELETE từng đợt nhỏ", Kind: "naive"},
			{ID: "drop-partition", Label: "Tách partition rồi DROP", Kind: "solution"},
		},
		Run: runArchive,
	}, lessonFS, "lesson/archive"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "11", ID: "pruning", Order: 2, Badge: "Query plan",
		Title:       "Query nào được lợi, query nào chịu thiệt",
		Description: "Cùng một bảng đã chia 12 tháng. Cách viết WHERE quyết định Postgres phải mở mấy partition.",
		Needs:       []string{"postgres"},
		Params:      []lab.Param{rows},
		Variants: []lab.Variant{
			{ID: "no-key", Label: "Chỉ lọc theo user_id", Kind: "naive"},
			{ID: "wrapped", Label: "Bọc cột thời gian trong hàm", Kind: "naive"},
			{ID: "range", Label: "Khoảng thời gian rõ ràng", Kind: "solution"},
		},
		Run: runPruning,
	}, lessonFS, "lesson/pruning"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

const months = 12

// month trả ngày đầu của tháng thứ i trong năm 2025, tính từ 0.
func month(i int) string {
	return time.Date(2025, time.Month(1+i), 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

// setup tạo bảng logs có dữ liệu trải đều 12 tháng của năm 2025.
func setup(ctx context.Context, pool *pgxpool.Pool, rows int, partitioned bool) error {
	var b strings.Builder
	b.WriteString(`CREATE TABLE logs (id bigint NOT NULL, user_id int NOT NULL, created_at timestamp NOT NULL, body text NOT NULL)`)
	if partitioned {
		b.WriteString(` PARTITION BY RANGE (created_at)`)
		for i := range months {
			fmt.Fprintf(&b, `; CREATE TABLE logs_2025_%02d PARTITION OF logs FOR VALUES FROM ('%s') TO ('%s')`, i+1, month(i), month(i+1))
		}
	}
	fmt.Fprintf(&b, `;
		INSERT INTO logs SELECT i, i %% 1000, timestamp '2025-01-01' + i * (interval '365 days' / (%[1]d + 1)), repeat('x', 80)
		FROM generate_series(1, %[1]d) i;
		CREATE INDEX ON logs (created_at);
		CREATE INDEX ON logs (user_id, created_at)`, rows)
	if _, err := pool.Exec(ctx, b.String()); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `VACUUM ANALYZE logs`)
	return err
}

// sizeMB cộng cả bảng, partition và index.
func sizeMB(ctx context.Context, pool *pgxpool.Pool) (mb float64, err error) {
	err = pool.QueryRow(ctx, `
		SELECT coalesce(sum(pg_total_relation_size(c.oid)), 0) / 1048576.0
		FROM pg_class c WHERE c.relnamespace = current_schema()::regnamespace AND c.relkind = 'r'`).Scan(&mb)
	return mb, err
}

// ---------- bài 1 ----------

func runArchive(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "11", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if err := setup(ctx, pool, p["rows"], variant == "drop-partition"); err != nil {
		return lab.Result{}, err
	}
	before, err := sizeMB(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	var lsn string
	if err := pool.QueryRow(ctx, `SELECT pg_current_wal_lsn()::text`).Scan(&lsn); err != nil {
		return lab.Result{}, err
	}
	em.Logf("Bảng %d dòng, %.0f MB kể cả index. Xóa tháng 1", p["rows"], before)

	exec := func(sql string) (int64, error) {
		tag, err := pool.Exec(ctx, sql)
		return tag.RowsAffected(), err
	}
	cutoff := month(1)
	start := time.Now()
	var longest time.Duration // transaction dài nhất
	step := func(sql string) (int64, error) {
		t := time.Now()
		n, err := exec(sql)
		longest = max(longest, time.Since(t))
		return n, err
	}
	switch variant {
	case "delete":
		_, err = step(`DELETE FROM logs WHERE created_at < '` + cutoff + `'`)
	case "delete-batches":
		for n := int64(1); n > 0 && err == nil; {
			n, err = step(`DELETE FROM logs WHERE ctid = ANY(ARRAY(
				SELECT ctid FROM logs WHERE created_at < '` + cutoff + `' LIMIT 5000))`)
		}
	default:
		if _, err = step(`ALTER TABLE logs DETACH PARTITION logs_2025_01 CONCURRENTLY`); err == nil {
			// Lúc này có thể chép logs_2025_01 ra kho lưu trữ trước khi xóa.
			_, err = step(`DROP TABLE logs_2025_01`)
		}
	}
	if err != nil {
		return lab.Result{}, err
	}
	elapsed := time.Since(start)
	vacuumStart := time.Now()
	if variant != "drop-partition" { // giống autovacuum sẽ làm sau đó
		if _, err := exec(`VACUUM logs`); err != nil {
			return lab.Result{}, err
		}
	}

	vacuum := time.Since(vacuumStart)

	var wal float64
	var left int
	if err := pool.QueryRow(ctx, `
		SELECT pg_wal_lsn_diff(pg_current_wal_lsn(), $1::pg_lsn)::float8 / 1048576.0,
		       (SELECT count(*) FROM logs WHERE created_at < $2::text::timestamp)`, lsn, cutoff).Scan(&wal, &left); err != nil {
		return lab.Result{}, err
	}
	after, err := sizeMB(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	freed := before - after
	em.Logf("Xóa mất %.0f ms, ghi %.1f MB WAL. Kích thước %.0f → %.0f MB", ms(elapsed), wal, before, after)
	good := left == 0 && freed > before/months/2
	summary := fmt.Sprintf("Đúng: xóa xong sau %.0f ms, trả lại %.0f MB đĩa.", ms(elapsed), freed)
	if !good {
		summary = "Dòng đã mất, nhưng đĩa gần như không được trả lại."
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "ms", Label: "Thời gian xóa", Value: ms(elapsed), Unit: "ms"},
		{Key: "longest", Label: "Câu lệnh lâu nhất", Value: ms(longest), Unit: "ms"},
		{Key: "vacuum", Label: "VACUUM phải dọn sau đó", Value: ms(vacuum), Unit: "ms"},
		{Key: "wal", Label: "WAL phải ghi", Value: wal, Unit: "MB"},
		{Key: "freed", Label: "Đĩa trả lại", Value: freed, Unit: "MB", Bad: !good},
	}}, nil
}

// ---------- bài 2 ----------

type planNode struct {
	Type     string     `json:"Node Type"`
	Relation string     `json:"Relation Name"`
	Hit      int        `json:"Shared Hit Blocks"`
	Read     int        `json:"Shared Read Blocks"`
	Loops    int        `json:"Actual Loops"`
	Plans    []planNode `json:"Plans"`
}

// scanned thu thập các partition thật sự bị đọc.
func (n planNode) scanned(out map[string]bool) {
	if n.Relation != "" && n.Loops > 0 {
		out[n.Relation] = true
	}
	for _, c := range n.Plans {
		c.scanned(out)
	}
}

var pruningQueries = map[string]string{
	"no-key":  `SELECT count(*) FROM logs WHERE user_id = 42`,
	"wrapped": `SELECT count(*) FROM logs WHERE user_id = 42 AND date_trunc('month', created_at) = '2025-06-01'`,
	"range":   `SELECT count(*) FROM logs WHERE user_id = 42 AND created_at >= '2025-06-01' AND created_at < '2025-07-01'`,
}

func runPruning(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "11", 1, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if err := setup(ctx, pool, p["rows"], true); err != nil {
		return lab.Result{}, err
	}
	sql := pruningQueries[variant]
	em.Log(sql)
	var raw []byte
	for range 2 { // lần đầu để dữ liệu vào cache
		if err := pool.QueryRow(ctx, `EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) `+sql).Scan(&raw); err != nil {
			return lab.Result{}, err
		}
	}
	var out []struct {
		Plan planNode
		Exec float64 `json:"Execution Time"`
		Time float64 `json:"Planning Time"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return lab.Result{}, err
	}
	parts := map[string]bool{}
	out[0].Plan.scanned(parts)
	pages := out[0].Plan.Hit + out[0].Plan.Read
	em.Logf("Mở %d/%d partition, chạm %d trang", len(parts), months, pages)
	good := len(parts) == 1
	summary := "Đúng: Postgres bỏ qua 11 partition không liên quan."
	if !good {
		summary = fmt.Sprintf("Sai: phải mở cả %d partition.", len(parts))
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "parts", Label: "Partition phải mở", Value: float64(len(parts)), Bad: !good},
		{Key: "pages", Label: "Trang chạm tới", Value: float64(pages)},
		{Key: "plan", Label: "Lập kế hoạch", Value: out[0].Time, Unit: "ms"},
		{Key: "exec", Label: "Thực thi", Value: out[0].Exec, Unit: "ms"},
	}}, nil
}

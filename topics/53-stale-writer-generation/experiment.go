// Package generation: chủ đề 53. Tiến trình chậm ghi đè dữ liệu mới, và job dọn dẹp xóa nhầm bản đang dùng.
// Dựa trên sự cố DNS của DynamoDB (AWS, tháng 10/2025).
package generation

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

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "53", ID: "overwrite", Order: 1, Badge: "Ghi đè bản mới",
		Title:       "Worker chậm áp lại kế hoạch cũ",
		Description: "Hai worker cùng áp kế hoạch DNS. Một worker kiểm tra xong thì bị khựng, tỉnh dậy ghi tiếp như chưa có gì.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "stall_ms", Label: "Worker A bị khựng (ms)", Default: 500, Min: 100, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "check-then-write", Label: "Kiểm tra trước, ghi sau", Kind: "naive"},
			{ID: "compare-and-set", Label: "So generation ngay trong câu ghi", Kind: "solution"},
			{ID: "row-lock", Label: "Khóa dòng từ lúc kiểm tra", Kind: "solution"},
		},
		Run: runOverwrite,
	}, lessonFS, "lesson/overwrite"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "53", ID: "cleanup", Order: 2, Badge: "Dọn nhầm",
		Title:       "Job dọn dẹp xóa đúng bản đang dùng",
		Description: "Job xóa kế hoạch cũ đang chạy thì có người quay về một kế hoạch cũ.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "stall_ms", Label: "Job dọn dẹp bị khựng (ms)", Default: 300, Min: 100, Max: 3000},
		},
		Variants: []lab.Variant{
			{ID: "check-in-code", Label: "Đọc bản đang dùng, rồi xóa các bản khác", Kind: "naive"},
			{ID: "lock-one-side", Label: "Chỉ job dọn dẹp khóa con trỏ", Kind: "naive"},
			{ID: "lock-both", Label: "Cả hai bên đều khóa con trỏ trước", Kind: "solution"},
			{ID: "foreign-key", Label: "Khóa ngoại: DB cấm xóa bản đang dùng", Kind: "solution"},
		},
		Run: runCleanup,
	}, lessonFS, "lesson/cleanup"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

const plans = 5

// open tạo 5 kế hoạch và con trỏ active. Bản foreign-key có thêm ràng buộc.
func open(ctx context.Context, active int, fk bool) (*pgxpool.Pool, func(), error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "53", 4, nil)
	if err != nil {
		return nil, nil, err
	}
	ref := ""
	if fk {
		ref = "REFERENCES plans (generation)"
	}
	if _, err = pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE plans (generation int PRIMARY KEY, ips text NOT NULL);
		INSERT INTO plans SELECT i, '10.0.0.' || i FROM generate_series(1, %d) i;
		CREATE TABLE active (id int PRIMARY KEY, generation int NOT NULL %s);
		INSERT INTO active VALUES (1, %d)`, plans, ref, active)); err == nil {
		err = labdb.Warm(ctx, pool, 3)
	}
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return pool, cleanup, nil
}

// resolve trả lời như DNS: IP của kế hoạch đang dùng, hoặc rỗng nếu kế hoạch đó không còn.
func resolve(ctx context.Context, pool *pgxpool.Pool) (gen int, ips string, err error) {
	err = pool.QueryRow(ctx, `
		SELECT a.generation, coalesce(p.ips, '') FROM active a LEFT JOIN plans p USING (generation) WHERE a.id = 1`).Scan(&gen, &ips)
	return gen, ips, err
}

// ---------- bài 1 ----------

func runOverwrite(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx, 1, false)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	stall := time.Duration(p["stall_ms"]) * time.Millisecond

	checked := make(chan struct{}) // A báo đã kiểm tra xong, để B chen vào đúng khoảng hở
	rejected := 0
	apply := func(who string, gen int, afterCheck func()) error {
		if variant == "row-lock" {
			return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				var cur int
				err := tx.QueryRow(ctx, `SELECT generation FROM active WHERE id = 1 FOR UPDATE`).Scan(&cur)
				afterCheck()
				if err != nil {
					return err
				}
				if cur >= gen {
					rejected++
					em.Logf("%s: đang dùng bản %d, bỏ qua bản %d", who, cur, gen)
					return nil
				}
				em.Logf("%s: ghi bản %d", who, gen)
				_, err = tx.Exec(ctx, `UPDATE active SET generation = $1 WHERE id = 1`, gen)
				return err
			})
		}
		var cur int
		err := pool.QueryRow(ctx, `SELECT generation FROM active WHERE id = 1`).Scan(&cur)
		if err == nil {
			em.Logf("%s: đang dùng bản %d, bản %d mới hơn, chuẩn bị ghi", who, cur, gen)
		}
		afterCheck()
		if err != nil {
			return err
		}
		if cur >= gen {
			rejected++
			return nil
		}
		sql := `UPDATE active SET generation = $1 WHERE id = 1`
		if variant == "compare-and-set" {
			sql += ` AND generation < $1`
		}
		tag, err := pool.Exec(ctx, sql, gen)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			rejected++
			em.Logf("%s: ghi bản %d bị từ chối, đã có bản mới hơn", who, gen)
			return nil
		}
		em.Logf("%s: đã ghi bản %d", who, gen)
		return nil
	}

	slow := make(chan error, 1)
	go func() {
		slow <- apply("Worker A", 2, func() {
			close(checked)
			em.Warnf("Worker A: khựng %.0f ms (GC, mạng, máy quá tải...)", ms(stall))
			time.Sleep(stall)
		})
	}()
	<-checked
	start := time.Now()
	errB := apply("Worker B", plans, func() {})
	waitB := time.Since(start)
	if err := errors.Join(errB, <-slow); err != nil {
		return lab.Result{}, err
	}

	gen, ips, err := resolve(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	em.Logf("Cuối cùng: bản %d (%s)", gen, ips)
	good := gen == plans
	summary := fmt.Sprintf("Đúng: hệ thống dùng bản mới nhất (%d).", gen)
	if !good {
		summary = fmt.Sprintf("Sai: bản %d đã được áp dụng, nhưng worker chậm kéo hệ thống về bản %d.", plans, gen)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "final", Label: "Bản đang dùng lúc cuối", Value: float64(gen), Bad: !good},
		{Key: "rejected", Label: "Lần ghi cũ bị từ chối", Value: float64(rejected)},
		{Key: "wait", Label: "Worker B mất", Value: ms(waitB), Unit: "ms"},
	}}, nil
}

// ---------- bài 2 ----------

func runCleanup(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx, plans, variant == "foreign-key")
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	stall := time.Duration(p["stall_ms"]) * time.Millisecond
	em.Logf("Có %d kế hoạch, đang dùng bản %d. Job dọn dẹp chỉ giữ 2 bản mới nhất", plans, plans)

	looked := make(chan struct{})
	const del = `DELETE FROM plans WHERE generation <= $1 AND generation <> $2`
	clean := func() error {
		if variant == "lock-one-side" || variant == "lock-both" {
			return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				var cur int
				err := tx.QueryRow(ctx, `SELECT generation FROM active WHERE id = 1 FOR UPDATE`).Scan(&cur)
				close(looked)
				if err != nil {
					return err
				}
				time.Sleep(stall)
				tag, err := tx.Exec(ctx, del, plans-2, cur)
				em.Logf("Job: xóa %d kế hoạch cũ", tag.RowsAffected())
				return err
			})
		}
		var cur int
		err := pool.QueryRow(ctx, `SELECT generation FROM active WHERE id = 1`).Scan(&cur)
		close(looked)
		if err != nil {
			return err
		}
		em.Logf("Job: bản %d đang được dùng, sẽ xóa các bản từ %d trở xuống", cur, plans-2)
		time.Sleep(stall)
		tag, err := pool.Exec(ctx, del, plans-2, cur)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23503" { // foreign_key_violation
			em.Warnf("Job: DB từ chối xóa vì có bản đang được dùng (%s). Để lần sau", pg.ConstraintName)
			return nil
		}
		em.Logf("Job: xóa %d kế hoạch cũ", tag.RowsAffected())
		return err
	}

	cleaner := make(chan error, 1)
	go func() { cleaner <- clean() }()
	<-looked
	// Bản 5 có lỗi, người trực quay về bản 1. Chỉ chuyển được nếu bản đó còn tồn tại.
	var moved int64
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if variant == "lock-both" {
			// Câu riêng: chờ khóa xong thì câu UPDATE phía dưới mới chụp snapshot mới và thấy đúng bảng plans.
			if _, err := tx.Exec(ctx, `SELECT 1 FROM active WHERE id = 1 FOR UPDATE`); err != nil {
				return err
			}
		}
		tag, err := tx.Exec(ctx, `
			UPDATE active SET generation = p.generation FROM plans p WHERE active.id = 1 AND p.generation = 1`)
		moved = tag.RowsAffected()
		return err
	})
	if err != nil {
		return lab.Result{}, errors.Join(err, <-cleaner)
	}
	if err := <-cleaner; err != nil {
		return lab.Result{}, err
	}

	gen, ips, err := resolve(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	rolledBack := moved == 1 && gen == 1
	em.Logf("Người trực: quay về bản 1, sửa được %d dòng", moved)
	em.Logf("Con trỏ trỏ tới bản %d, DNS trả lời %q", gen, ips)
	good := ips != ""
	summary := "Đúng: DNS luôn có câu trả lời."
	switch {
	case !good:
		summary = fmt.Sprintf("Sai: DNS trả lời rỗng, vì bản %d đang dùng vừa bị xóa.", gen)
	case !rolledBack:
		summary = fmt.Sprintf("Đúng: DNS vẫn trả lời. Người trực được báo bản 1 không còn, hệ thống giữ bản %d.", gen)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "dns", Label: "DNS trả lời được", Value: b2f(good), Bad: !good},
		{Key: "gen", Label: "Bản đang trỏ tới", Value: float64(gen)},
		{Key: "rolled", Label: "Quay về bản 1 thành công", Value: b2f(rolledBack)},
	}}, nil
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

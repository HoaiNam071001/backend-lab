// Package auditlog: chủ đề 47. Nhật ký mà người có quyền vào database cũng không lén sửa được.
package auditlog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"strconv"
	"sync"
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
		Topic: "47", ID: "tamper", Order: 1, Badge: "Phát hiện sửa",
		Title:       "Admin tự xóa dấu vết của mình",
		Description: "Người có toàn quyền trên database muốn giấu một việc đã làm. Bốn cách phá, mỗi kiểu nhật ký bắt được mấy cách?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "events", Label: "Số dòng nhật ký", Default: 1000, Min: 20, Max: 20000},
		},
		Variants: []lab.Variant{
			{ID: "plain", Label: "Bảng log bình thường", Kind: "naive"},
			{ID: "row-hash", Label: "Mỗi dòng có hash riêng", Kind: "naive"},
			{ID: "chain", Label: "Hash nối chuỗi", Kind: "naive"},
			{ID: "anchored", Label: "Hash nối chuỗi, gửi mốc ra ngoài", Kind: "solution"},
		},
		Run: runTamper,
	}, lessonFS, "lesson/tamper"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "47", ID: "concurrent", Order: 2, Badge: "Nhiều người ghi",
		Title:       "Chuỗi hash rẽ nhánh khi ghi cùng lúc",
		Description: "Muốn nối chuỗi thì phải biết hash của dòng cuối. Hai request cùng đọc một dòng cuối thì sao?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "workers", Label: "Số request cùng lúc", Default: 16, Min: 4, Max: 50},
			{Key: "events", Label: "Tổng số việc", Default: 200, Min: 50, Max: 2000},
			{Key: "work_ms", Label: "Phần còn lại của transaction (ms)", Default: 5, Min: 2, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "read-last", Label: "Đọc dòng cuối rồi ghi", Kind: "naive"},
			{ID: "lock", Label: "Khóa, mỗi lúc một người nối", Kind: "solution"},
			{ID: "sealer", Label: "Ghi trước, một tiến trình nối sau", Kind: "solution"},
		},
		Run: runConcurrent,
	}, lessonFS, "lesson/concurrent"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- bài 1 ----------

type event struct {
	id     int64
	actor  string
	action string
	hash   []byte
}

// digest băm nội dung một dòng, kèm hash của dòng trước nếu có. %q để hai trường không dính vào nhau.
func digest(prev []byte, e event) []byte {
	h := sha256.Sum256(fmt.Appendf(nil, "%x|%d|%q|%q", prev, e.id, e.actor, e.action))
	return h[:]
}

// anchor là mốc gửi sang nơi mà admin database không với tới (hệ thống khác, kho ghi một lần...).
type anchor struct {
	count int
	head  []byte
}

// verify đọc cả bảng và trả lý do nếu thấy dấu hiệu bị sửa, "" nếu thấy bình thường.
func verify(ctx context.Context, tx pgx.Tx, variant string, out anchor) (string, error) {
	if variant == "plain" {
		return "", nil // không có gì để so
	}
	rows, err := tx.Query(ctx, `SELECT id, actor, action, hash FROM audit ORDER BY id`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var prev []byte
	n := 0
	for rows.Next() {
		var e event
		if err := rows.Scan(&e.id, &e.actor, &e.action, &e.hash); err != nil {
			return "", err
		}
		if !bytes.Equal(e.hash, digest(prev, e)) {
			return fmt.Sprintf("dòng %d không khớp hash", e.id), nil
		}
		if n++; variant != "row-hash" {
			prev = e.hash
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if variant == "anchored" && (n != out.count || !bytes.Equal(prev, out.head)) {
		return fmt.Sprintf("mốc bên ngoài ghi %d dòng, hash %x…, database có %d dòng, hash %x…", out.count, out.head[:4], n, prev[:min(4, len(prev))]), nil
	}
	return "", nil
}

// writeHashes tính lại hash cho mọi dòng từ đầu. Vừa dùng để dựng bảng, vừa là thứ kẻ phá làm được khi biết công thức.
func writeHashes(ctx context.Context, tx pgx.Tx, variant string) (anchor, error) {
	rows, err := tx.Query(ctx, `SELECT id, actor, action FROM audit ORDER BY id`)
	if err != nil {
		return anchor{}, err
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (e event, err error) {
		return e, r.Scan(&e.id, &e.actor, &e.action)
	})
	if err != nil {
		return anchor{}, err
	}
	ids, hashes := make([]int64, len(all)), make([][]byte, len(all))
	var prev []byte
	for i, e := range all {
		h := digest(prev, e)
		ids[i], hashes[i] = e.id, h
		if variant != "row-hash" {
			prev = h
		}
	}
	_, err = tx.Exec(ctx, `UPDATE audit SET hash = u.h FROM unnest($1::bigint[], $2::bytea[]) AS u(id, h) WHERE audit.id = u.id`, ids, hashes)
	return anchor{len(all), prev}, err
}

func runTamper(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "47", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	n := p["events"]
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE audit (id bigint PRIMARY KEY, actor text NOT NULL, action text NOT NULL, hash bytea);
		INSERT INTO audit SELECT i, 'user-' || i %% 7, 'xem hồ sơ ' || i FROM generate_series(1, %d) i;
		UPDATE audit SET actor = 'admin', action = 'tự chuyển 500 triệu' WHERE id = %d`, n, n/2)); err != nil {
		return lab.Result{}, err
	}
	var out anchor
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) (err error) { out, err = writeHashes(ctx, tx, variant); return err }); err != nil {
		return lab.Result{}, err
	}

	edit := `UPDATE audit SET action = 'xem báo cáo' WHERE id = ` + strconv.Itoa(n/2)
	attacks := []struct {
		name string
		do   func(tx pgx.Tx) error
	}{
		{"Không ai phá gì", func(pgx.Tx) error { return nil }},
		{"Sửa một dòng", func(tx pgx.Tx) error { _, err := tx.Exec(ctx, edit); return err }},
		{"Xóa một dòng ở giữa", func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM audit WHERE id = $1`, n/2)
			return err
		}},
		{"Xóa mọi dòng từ đó về cuối", func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM audit WHERE id >= $1`, n/2)
			return err
		}},
		{"Sửa rồi tính lại mọi hash", func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, edit); err != nil {
				return err
			}
			_, err := writeHashes(ctx, tx, variant)
			return err
		}},
	}
	caught, falseAlarm := 0, false
	for i, a := range attacks {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return lab.Result{}, err
		}
		why := ""
		if err = a.do(tx); err == nil {
			why, err = verify(ctx, tx, variant, out)
		}
		if err = errors.Join(err, tx.Rollback(ctx)); err != nil { // hoàn lại để thử cách phá tiếp theo
			return lab.Result{}, err
		}
		switch {
		case i == 0:
			falseAlarm = why != ""
			em.Logf("%s: kiểm tra thấy bình thường = %v", a.name, !falseAlarm)
		case why != "":
			caught++
			em.Logf("%s: BỊ BẮT, %s", a.name, why)
		default:
			em.Warnf("%s: trót lọt", a.name)
		}
	}
	total := len(attacks) - 1
	good := caught == total && !falseAlarm
	summary := fmt.Sprintf("Đúng: cả %d cách phá đều bị phát hiện.", total)
	if !good {
		summary = fmt.Sprintf("Sai: chỉ phát hiện %d trong %d cách phá.", caught, total)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "caught", Label: "Cách phá bị phát hiện", Value: float64(caught), Unit: fmt.Sprintf("/ %d", total), Bad: !good},
		{Key: "false_alarm", Label: "Báo nhầm khi không ai phá", Value: b2f(falseAlarm), Bad: falseAlarm},
	}}, nil
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ---------- bài 2 ----------

func runConcurrent(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers, events := p["workers"], p["events"]
	work := time.Duration(p["work_ms"]) * time.Millisecond
	pool, cleanup, err := labdb.Sandbox(ctx, "47", int32(workers+2), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	// events: việc đã xảy ra. chain: thứ tự nối chuỗi, mỗi mắt xích trỏ về mắt trước.
	if _, err := pool.Exec(ctx, `
		CREATE TABLE events (id bigserial PRIMARY KEY, action text NOT NULL);
		CREATE TABLE chain (seq bigserial PRIMARY KEY, event_id bigint NOT NULL UNIQUE, prev bytea NOT NULL, hash bytea NOT NULL)`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, workers+2); err != nil {
		return lab.Result{}, err
	}

	// link nối một việc vào cuối chuỗi.
	link := func(tx pgx.Tx, id int64, action string) error {
		prev := []byte{}
		err := tx.QueryRow(ctx, `SELECT hash FROM chain ORDER BY seq DESC LIMIT 1`).Scan(&prev)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO chain (event_id, prev, hash) VALUES ($1, $2, $3)`, id, prev, digest(prev, event{id: id, action: action}))
		return err
	}
	do := func(i int) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if variant == "lock" {
				if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(47)`); err != nil {
					return err
				}
			}
			action := "việc " + strconv.Itoa(i)
			var id int64
			if err := tx.QueryRow(ctx, `INSERT INTO events (action) VALUES ($1) RETURNING id`, action).Scan(&id); err != nil {
				return err
			}
			if variant != "sealer" {
				if err := link(tx, id, action); err != nil {
					return err
				}
			}
			time.Sleep(work) // phần nghiệp vụ còn lại
			return nil
		})
	}

	stop, sealed := make(chan struct{}), make(chan error, 1)
	if variant == "sealer" {
		go func() { sealed <- sealLoop(ctx, pool, stop, link) }()
	} else {
		sealed <- nil
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	start := time.Now()
	for range workers {
		wg.Go(func() {
			for i := next.Add(1); i <= int64(events); i = next.Add(1) {
				if err := do(int(i)); err != nil {
					errs <- err
					return
				}
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)
	close(stop)
	close(errs)
	err = <-sealed
	for e := range errs {
		err = errors.Join(err, e)
	}
	if err != nil {
		return lab.Result{}, err
	}

	var forks, linked int
	if err := pool.QueryRow(ctx, `
		SELECT coalesce(sum(n - 1), 0)::int, coalesce(sum(n), 0)::int
		FROM (SELECT count(*) AS n FROM chain GROUP BY prev) t`).Scan(&forks, &linked); err != nil {
		return lab.Result{}, err
	}
	rate := float64(events) / elapsed.Seconds()
	em.Logf("%d việc, %d mắt xích, %d mắt xích trỏ trùng về một chỗ, %.0f việc/giây", events, linked, forks, rate)
	good := forks == 0 && linked == events
	summary := fmt.Sprintf("Đúng: một chuỗi thẳng %d mắt xích, %.0f việc/giây.", linked, rate)
	if !good {
		summary = fmt.Sprintf("Sai: chuỗi rẽ nhánh %d lần, không biết nhánh nào là thật.", forks)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "forks", Label: "Số lần rẽ nhánh", Value: float64(forks), Bad: forks > 0},
		{Key: "linked", Label: "Việc đã vào chuỗi", Value: float64(linked), Bad: linked != events},
		{Key: "rate", Label: "Thông lượng", Value: rate, Unit: "việc/s"},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

// sealLoop là người duy nhất nối chuỗi: gom các việc đã commit mà chưa được nối, mỗi 20 ms một lượt.
func sealLoop(ctx context.Context, pool *pgxpool.Pool, stop <-chan struct{}, link func(pgx.Tx, int64, string) error) error {
	seal := func() error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			// Tìm "chưa có trong chain" chứ không phải "id > id cuối": việc có id nhỏ có thể commit muộn.
			rows, err := tx.Query(ctx, `
				SELECT e.id, e.action FROM events e
				WHERE NOT EXISTS (SELECT 1 FROM chain c WHERE c.event_id = e.id) ORDER BY e.id`)
			if err != nil {
				return err
			}
			todo, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (e event, err error) { return e, r.Scan(&e.id, &e.action) })
			if err != nil {
				return err
			}
			for _, e := range todo {
				if err := link(tx, e.id, e.action); err != nil {
					return err
				}
			}
			return nil
		})
	}
	t := time.NewTicker(20 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return seal() // nối nốt phần còn lại
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if err := seal(); err != nil {
				return err
			}
		}
	}
}

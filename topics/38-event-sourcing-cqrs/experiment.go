// Package eventsourcing: chủ đề 38. Lưu chuỗi sự kiện thay vì trạng thái: ghi cho đúng, dựng bảng đọc, và sống chung với sự kiện cũ.
package eventsourcing

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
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
		Topic: "38", ID: "append", Order: 1, Badge: "Ghi sự kiện",
		Title:       "Hai người cùng rút, sự kiện nào cũng hợp lệ",
		Description: "Số dư không nằm ở cột nào, mà tính từ các sự kiện. Vậy lấy gì để khóa?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "workers", Label: "Số người cùng rút", Default: 10, Min: 2, Max: 40},
			{Key: "deposit", Label: "Tiền ban đầu", Help: "Mỗi người rút 100", Default: 500, Min: 100, Max: 2000},
		},
		Variants: []lab.Variant{
			{ID: "append-only", Label: "Kiểm tra số dư rồi ghi thêm sự kiện", Kind: "naive"},
			{ID: "expected-version", Label: "Ghi kèm số phiên bản mong đợi", Kind: "solution"},
		},
		Run: runAppend,
	}, lessonFS, "lesson/append"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "38", ID: "projection", Order: 2, Badge: "CQRS",
		Title:       "Bảng để đọc lệch dần so với sự kiện",
		Description: "Đọc từ sự kiện thì chậm, nên dựng một bảng số dư riêng để đọc. Cập nhật bảng đó thế nào để không lệch khi server chết?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "events", Label: "Số sự kiện", Default: 300, Min: 50, Max: 3000},
			{Key: "crash_every", Label: "Cứ mấy sự kiện thì chết một lần", Default: 13, Min: 5, Max: 40},
		},
		Variants: []lab.Variant{
			{ID: "dual-write", Label: "Ghi sự kiện, rồi cập nhật bảng đọc", Kind: "naive"},
			{ID: "position-after", Label: "Cập nhật bảng, rồi lưu vị trí đã đọc", Kind: "naive"},
			{ID: "same-tx", Label: "Bảng và vị trí trong cùng transaction", Kind: "solution"},
		},
		Run: runProjection,
	}, lessonFS, "lesson/projection"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "38", ID: "old-events", Order: 3, Badge: "Sự kiện cũ",
		Title:       "Sự kiện từ ba năm trước, đọc bằng code hôm nay",
		Description: "Ngày xưa số tiền ghi bằng nghìn đồng, giờ ghi bằng đồng. Sự kiện đã ghi thì không sửa được.",
		Params: []lab.Param{
			{Key: "old", Label: "Số sự kiện kiểu cũ", Default: 30, Min: 1, Max: 1000},
			{Key: "new", Label: "Số sự kiện kiểu mới", Default: 70, Min: 1, Max: 1000},
		},
		Variants: []lab.Variant{
			{ID: "assume-new", Label: "Đổi struct, đọc thẳng", Kind: "naive"},
			{ID: "upcast", Label: "Nâng sự kiện cũ lên bản mới lúc đọc", Kind: "solution"},
		},
		Run: runOldEvents,
	}, lessonFS, "lesson/old-events"))
}

const eventsSQL = `
CREATE TABLE events (
	id      bigserial PRIMARY KEY,
	stream  int NOT NULL,
	version int NOT NULL,
	amount  int NOT NULL   -- dương là nạp, âm là rút
);`

// ---------- bài 1 ----------

var errNotEnough = errors.New("không đủ tiền")

func isUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// withdraw dựng lại số dư từ sự kiện, kiểm tra, rồi ghi thêm một sự kiện rút.
func withdraw(ctx context.Context, pool *pgxpool.Pool) error {
	var balance, version int
	if err := pool.QueryRow(ctx, `SELECT coalesce(sum(amount), 0), coalesce(max(version), 0) FROM events WHERE stream = 1`).Scan(&balance, &version); err != nil {
		return err
	}
	if balance < 100 {
		return errNotEnough
	}
	time.Sleep(5 * time.Millisecond) // luật nghiệp vụ khác
	_, err := pool.Exec(ctx, `INSERT INTO events (stream, version, amount) VALUES (1, $1, -100)`, version+1)
	return err
}

func runAppend(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers := p["workers"]
	pool, cleanup, err := labdb.Sandbox(ctx, "38", int32(workers), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, eventsSQL+fmt.Sprintf(`INSERT INTO events (stream, version, amount) VALUES (1, 1, %d)`, p["deposit"])); err != nil {
		return lab.Result{}, err
	}
	if variant == "expected-version" {
		// Mỗi số phiên bản chỉ có một chủ. Ai tới sau thì INSERT lỗi.
		if _, err := pool.Exec(ctx, `ALTER TABLE events ADD UNIQUE (stream, version)`); err != nil {
			return lab.Result{}, err
		}
	}
	if err := labdb.Warm(ctx, pool, workers); err != nil {
		return lab.Result{}, err
	}
	var okCount, refused, retries atomic.Int64
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for { // mỗi lần đụng nhau thì có ít nhất một người xong, nên vòng này luôn dừng
				err := withdraw(ctx, pool)
				switch {
				case err == nil:
					okCount.Add(1)
				case errors.Is(err, errNotEnough):
					refused.Add(1)
				case isUniqueViolation(err):
					retries.Add(1)
					continue // có người chen vào: dựng lại số dư và kiểm tra lại từ đầu
				default:
					errs <- err
				}
				return
			}
		})
	}
	wg.Wait()
	close(errs)
	if err := <-errs; err != nil {
		return lab.Result{}, err
	}
	var balance int
	if err := pool.QueryRow(ctx, `SELECT sum(amount) FROM events`).Scan(&balance); err != nil {
		return lab.Result{}, err
	}
	em.Logf("%d người rút được, %d bị từ chối, %d lần phải thử lại. Số dư: %d", okCount.Load(), refused.Load(), retries.Load(), balance)
	good := balance >= 0
	summary := fmt.Sprintf("Đúng: %d người rút được, số dư còn %d.", okCount.Load(), balance)
	if !good {
		summary = fmt.Sprintf("Sai: số dư âm %d dù ai cũng đã kiểm tra trước khi rút.", -balance)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "balance", Label: "Số dư cuối", Value: float64(balance), Bad: !good},
		{Key: "ok", Label: "Người rút được", Value: float64(okCount.Load())},
		{Key: "retries", Label: "Lần thử lại", Value: float64(retries.Load())},
	}}, nil
}

// ---------- bài 2 ----------

const applyEvent = `
INSERT INTO balances AS b VALUES ($1, $2)
ON CONFLICT (stream) DO UPDATE SET balance = b.balance + excluded.balance`

func runProjection(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "38", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, eventsSQL+`
		CREATE TABLE balances (stream int PRIMARY KEY, balance int NOT NULL);  -- bảng để đọc
		CREATE TABLE positions (projection text PRIMARY KEY, last_id bigint NOT NULL);
		INSERT INTO positions VALUES ('balances', 0)`); err != nil {
		return lab.Result{}, err
	}
	n, crashEvery := p["events"], p["crash_every"]
	crashes := 0
	for i := 1; i <= n; i++ {
		stream, amount := i%10, 10
		if _, err := pool.Exec(ctx, `INSERT INTO events (stream, version, amount) VALUES ($1, $2, $3)`, stream, i/10+1, amount); err != nil {
			return lab.Result{}, err
		}
		if variant == "dual-write" {
			if i%crashEvery == 0 {
				crashes++ // chết sau khi ghi sự kiện, trước khi cập nhật bảng đọc
				continue
			}
			if _, err := pool.Exec(ctx, applyEvent, stream, amount); err != nil {
				return lab.Result{}, err
			}
		}
	}

	if variant != "dual-write" {
		// Projector: một tiến trình riêng, đọc sự kiện theo thứ tự từ vị trí đã lưu.
		crashedAt := map[int64]bool{}
		for {
			var id int64
			var stream, amount int
			err := pool.QueryRow(ctx, `
				SELECT id, stream, amount FROM events
				WHERE id > (SELECT last_id FROM positions WHERE projection = 'balances') ORDER BY id LIMIT 1`).Scan(&id, &stream, &amount)
			if errors.Is(err, pgx.ErrNoRows) {
				break
			}
			if err != nil {
				return lab.Result{}, err
			}
			crash := id%int64(crashEvery) == 0 && !crashedAt[id]
			crashedAt[id] = crash
			const savePos = `UPDATE positions SET last_id = $1 WHERE projection = 'balances'`
			if variant == "same-tx" {
				err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
					if _, err := tx.Exec(ctx, applyEvent, stream, amount); err != nil {
						return err
					}
					if crash {
						return errCrash
					}
					_, err := tx.Exec(ctx, savePos, id)
					return err
				})
			} else if _, err = pool.Exec(ctx, applyEvent, stream, amount); err == nil {
				if crash {
					err = errCrash
				} else {
					_, err = pool.Exec(ctx, savePos, id)
				}
			}
			if errors.Is(err, errCrash) {
				crashes++ // bật lại, đọc tiếp từ vị trí đã lưu
			} else if err != nil {
				return lab.Result{}, err
			}
		}
	}

	var truth, shown, wrong int
	if err := pool.QueryRow(ctx, `
		SELECT sum(e.total), sum(coalesce(b.balance, 0)), count(*) FILTER (WHERE e.total IS DISTINCT FROM b.balance)
		FROM (SELECT stream, sum(amount)::int AS total FROM events GROUP BY stream) e LEFT JOIN balances b USING (stream)`).Scan(&truth, &shown, &wrong); err != nil {
		return lab.Result{}, err
	}
	em.Logf("%d lần chết. Theo sự kiện: %d. Bảng để đọc: %d. %d/10 tài khoản hiện sai", crashes, truth, shown, wrong)
	good := wrong == 0
	summary := fmt.Sprintf("Đúng: bảng đọc khớp với sự kiện sau %d lần chết.", crashes)
	if shown < truth {
		summary = fmt.Sprintf("Sai: bảng đọc thiếu %d, và không có gì nhắc phải bù.", truth-shown)
	} else if shown > truth {
		summary = fmt.Sprintf("Sai: bảng đọc thừa %d vì có sự kiện được tính hai lần.", shown-truth)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "diff", Label: "Bảng đọc lệch", Value: float64(shown - truth), Bad: !good},
		{Key: "wrong", Label: "Tài khoản hiện sai", Value: float64(wrong), Unit: "/ 10", Bad: !good},
		{Key: "crashes", Label: "Lần chết", Value: float64(crashes)},
	}}, nil
}

var errCrash = errors.New("projector chết")

// ---------- bài 3 ----------

// deposited là hình dạng hiện tại của sự kiện. Mọi code nghiệp vụ chỉ biết hình dạng này.
type deposited struct {
	Amount int `json:"amount"` // đồng
}

type stored struct {
	Version int             `json:"v"`
	Data    json.RawMessage `json:"data"`
}

// decode đọc một sự kiện đã lưu. upcast: gặp bản cũ thì đổi sang hình dạng hiện tại ngay ở cửa vào.
func decode(raw []byte, upcast bool) (deposited, error) {
	var s stored
	if err := json.Unmarshal(raw, &s); err != nil {
		return deposited{}, err
	}
	var d deposited
	if err := json.Unmarshal(s.Data, &d); err != nil {
		return deposited{}, err
	}
	if upcast && s.Version == 1 {
		d.Amount *= 1000 // bản 1 ghi bằng nghìn đồng
	}
	return d, nil
}

func runOldEvents(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	var log [][]byte
	for range p["old"] {
		log = append(log, []byte(`{"v":1,"data":{"amount":50}}`)) // 50 nghìn đồng
	}
	for range p["new"] {
		log = append(log, []byte(`{"v":2,"data":{"amount":50000}}`))
	}
	em.Logf("Sự kiện cũ: %s", log[0])
	em.Logf("Sự kiện mới: %s", log[len(log)-1])
	balance := 0
	for _, raw := range log {
		d, err := decode(raw, variant == "upcast")
		if err != nil {
			return lab.Result{}, err
		}
		balance += d.Amount
	}
	truth := 50000 * len(log)
	em.Logf("Tính lại từ đầu: %d đồng, đúng ra là %d đồng", balance, truth)
	good := balance == truth
	summary := fmt.Sprintf("Đúng: %d sự kiện, cũ lẫn mới, ra đúng %d đồng.", len(log), balance)
	if !good {
		summary = fmt.Sprintf("Sai: thiếu %d đồng. Sự kiện cũ vẫn đọc được, chỉ là hiểu nhầm.", truth-balance)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "balance", Label: "Số dư tính lại", Value: float64(balance), Unit: "đồng", Bad: !good},
		{Key: "missing", Label: "Thiếu", Value: float64(truth - balance), Unit: "đồng", Bad: !good},
	}}, nil
}

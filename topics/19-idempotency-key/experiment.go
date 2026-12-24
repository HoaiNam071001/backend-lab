// Package idempotency: chủ đề 19. Client gọi lại một thao tác nhiều lần mà chỉ được thực hiện một lần.
package idempotency

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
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
		Topic: "19", ID: "double-charge", Order: 1, Badge: "Cơ bản",
		Title:       "Bấm Thanh toán hai lần",
		Description: "Mạng chậm, người dùng bấm lại, app cũng tự retry. Nhiều request giống hệt nhau tới gần như cùng lúc.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "copies", Label: "Số request giống nhau", Default: 5, Min: 2, Max: 40},
			{Key: "work_ms", Label: "Xử lý thanh toán (ms)", Default: 30, Min: 5, Max: 500},
		},
		Variants: []lab.Variant{
			{ID: "no-key", Label: "Không có idempotency key", Kind: "naive"},
			{ID: "check-first", Label: "Kiểm tra key trước rồi mới làm", Kind: "naive"},
			{ID: "unique-key", Label: "Giữ chỗ bằng khóa duy nhất", Kind: "solution"},
		},
		Run: runDoubleCharge,
	}, lessonFS, "lesson/double-charge"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "19", ID: "key-reuse", Order: 2, Badge: "Key dùng lại",
		Title:       "Cùng key nhưng khác số tiền",
		Description: "Client có lỗi, dùng lại key cũ cho một lần thanh toán khác.",
		Needs:       []string{"postgres"},
		Variants: []lab.Variant{
			{ID: "ignore-payload", Label: "Thấy key cũ thì trả kết quả cũ", Kind: "naive"},
			{ID: "compare-hash", Label: "So hash của nội dung", Kind: "solution"},
		},
		Run: runKeyReuse,
	}, lessonFS, "lesson/key-reuse"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "19", ID: "crash", Order: 3, Badge: "Chết giữa chừng",
		Title:       "Server chết ngay sau khi cổng thanh toán trừ tiền",
		Description: "Tiền đã trừ ở cổng thanh toán, nhưng server chưa kịp ghi lại. Client gọi lại với cùng key.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "lease_ms", Label: "Coi như đã chết sau (ms)", Default: 200, Min: 50, Max: 2000},
			{Key: "retries", Label: "Client gọi lại (lần)", Default: 5, Min: 3, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "stuck", Label: "Thấy đang xử lý thì báo 409", Kind: "naive"},
			{ID: "blind-redo", Label: "Quá hạn thì làm lại từ đầu", Kind: "naive"},
			{ID: "gateway-key", Label: "Quá hạn thì làm lại, gửi kèm key cho cổng", Kind: "solution"},
		},
		Run: runCrash,
	}, lessonFS, "lesson/crash"))
}

const schema = `
	CREATE TABLE payments (id bigserial PRIMARY KEY, amount int NOT NULL);
	CREATE TABLE idempotency_keys (
		key        text PRIMARY KEY,
		body_hash  text NOT NULL,
		response   text,                                 -- NULL: đang xử lý
		locked_at  timestamptz NOT NULL DEFAULT now()
	);
	CREATE TABLE seen_keys (key text, response text)     -- bản check-first: không có ràng buộc duy nhất`

func open(ctx context.Context, conns int) (*pgxpool.Pool, func(), error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "19", int32(conns), nil)
	if err != nil {
		return nil, nil, err
	}
	if _, err = pool.Exec(ctx, schema); err == nil {
		err = labdb.Warm(ctx, pool, conns)
	}
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return pool, cleanup, nil
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// charge là việc thật: ghi một khoản thanh toán, trả câu trả lời cho client.
func charge(ctx context.Context, q querier, amount int, work time.Duration) (string, error) {
	time.Sleep(work)
	var id int64
	err := q.QueryRow(ctx, `INSERT INTO payments (amount) VALUES ($1) RETURNING id`, amount).Scan(&id)
	return fmt.Sprintf("đã trả %d, mã #%d", amount, id), err
}

func hash(body string) string {
	s := sha256.Sum256([]byte(body))
	return hex.EncodeToString(s[:])
}

var errKeyReused = errors.New("422: key này đã dùng cho một request khác nội dung")

// payOnce: giữ chỗ, làm việc và lưu câu trả lời trong cùng một transaction.
func payOnce(ctx context.Context, pool *pgxpool.Pool, key string, amount int, work time.Duration, checkHash bool) (resp string, err error) {
	body := hash(fmt.Sprintf("amount=%d", amount))
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Request thứ hai cùng key sẽ đứng chờ ở đúng câu này tới khi request đầu commit hoặc rollback.
		tag, err := tx.Exec(ctx, `
			INSERT INTO idempotency_keys (key, body_hash) VALUES ($1, $2) ON CONFLICT (key) DO NOTHING`, key, body)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var oldHash string
			if err := tx.QueryRow(ctx, `SELECT body_hash, response FROM idempotency_keys WHERE key = $1`, key).Scan(&oldHash, &resp); err != nil {
				return err
			}
			if checkHash && oldHash != body {
				return errKeyReused
			}
			return nil
		}
		if resp, err = charge(ctx, tx, amount, work); err != nil {
			return err // rollback cả dòng giữ chỗ: client gọi lại được
		}
		_, err = tx.Exec(ctx, `UPDATE idempotency_keys SET response = $2 WHERE key = $1`, key, resp)
		return err
	})
	return resp, err
}

// ---------- bài 1 ----------

func runDoubleCharge(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	copies, work := p["copies"], time.Duration(p["work_ms"])*time.Millisecond
	pool, cleanup, err := open(ctx, copies)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()

	const key, amount = "don-hang-42", 100
	pay := func() (string, error) {
		switch variant {
		case "no-key":
			return charge(ctx, pool, amount, work)
		case "check-first":
			var resp string
			err := pool.QueryRow(ctx, `SELECT response FROM seen_keys WHERE key = $1`, key).Scan(&resp)
			if !errors.Is(err, pgx.ErrNoRows) {
				return resp, err
			}
			if resp, err = charge(ctx, pool, amount, work); err != nil {
				return "", err
			}
			_, err = pool.Exec(ctx, `INSERT INTO seen_keys VALUES ($1, $2)`, key, resp)
			return resp, err
		default:
			return payOnce(ctx, pool, key, amount, work, true)
		}
	}

	var (
		mu        sync.Mutex
		responses = map[string]int{}
		all       error
		wg        sync.WaitGroup
	)
	for range copies {
		wg.Go(func() {
			resp, err := pay()
			mu.Lock()
			defer mu.Unlock()
			responses[resp]++
			all = errors.Join(all, err)
		})
	}
	wg.Wait()
	if all != nil {
		return lab.Result{}, all
	}
	for r, n := range responses {
		em.Logf("%d client nhận: %s", n, r)
	}
	charges, err := countPayments(ctx, pool)
	if err != nil {
		return lab.Result{}, err
	}
	good := charges == 1 && len(responses) == 1
	summary := fmt.Sprintf("Đúng: %d request, trừ tiền một lần, ai cũng nhận cùng một câu trả lời.", copies)
	if !good {
		summary = fmt.Sprintf("Sai: khách bị trừ tiền %d lần.", charges)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "charges", Label: "Số lần trừ tiền", Value: float64(charges), Bad: charges != 1},
		{Key: "responses", Label: "Câu trả lời khác nhau", Value: float64(len(responses)), Bad: len(responses) != 1},
		{Key: "requests", Label: "Số request", Value: float64(copies)},
	}}, nil
}

func countPayments(ctx context.Context, pool *pgxpool.Pool) (n int, err error) {
	err = pool.QueryRow(ctx, `SELECT count(*) FROM payments`).Scan(&n)
	return n, err
}

// ---------- bài 2 ----------

func runKeyReuse(ctx context.Context, variant string, _ map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx, 2)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	const key = "key-viet-cung-trong-code"
	check := variant == "compare-hash"

	first, err := payOnce(ctx, pool, key, 10, 0, check)
	if err != nil {
		return lab.Result{}, err
	}
	em.Logf("Trả 10  → %s", first)
	again, err := payOnce(ctx, pool, key, 10, 0, check)
	if err != nil {
		return lab.Result{}, err
	}
	em.Logf("Trả 10 (gọi lại thật) → %s", again)
	second, err := payOnce(ctx, pool, key, 500, 0, check)
	if err != nil && !errors.Is(err, errKeyReused) {
		return lab.Result{}, err
	}
	told := err != nil
	if told {
		em.Logf("Trả 500 → %v", err)
	} else {
		em.Warnf("Trả 500 → 200 OK, %s", second)
	}

	summary := "Đúng: client biết ngay mình dùng sai key, lần gọi lại thật vẫn được trả kết quả cũ."
	if !told {
		summary = "Sai: client tưởng đã trả 500, thật ra chưa có đồng nào."
	}
	return lab.Result{OK: told && again == first, Summary: summary, Metrics: []lab.Metric{
		{Key: "silent", Label: "Thanh toán mất mà không ai báo", Value: b2f(!told), Bad: !told},
		{Key: "replayed", Label: "Lần gọi lại nhận đúng kết quả cũ", Value: b2f(again == first), Bad: again != first},
	}}, nil
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ---------- bài 3 ----------

// gateway giả lập cổng thanh toán bên ngoài: không nằm trong transaction của ta, đã trừ là trừ.
// Có gửi key thì nó nhớ và không trừ lần hai, như Stripe và đa số cổng thanh toán.
type gateway struct {
	charges int
	byKey   map[string]string
}

func (g *gateway) charge(key string, amount int) string {
	if r, ok := g.byKey[key]; ok && key != "" {
		return r
	}
	g.charges++
	r := fmt.Sprintf("cổng đã trừ %d, giao dịch G%d", amount, g.charges)
	if key != "" {
		g.byKey[key] = r
	}
	return r
}

var (
	errCrashed    = errors.New("server chết, client không nhận được gì")
	errProcessing = errors.New("409: đang xử lý")
)

func runCrash(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := open(ctx, 2)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	const key, amount = "don-hang-42", 100
	lease := time.Duration(p["lease_ms"]) * time.Millisecond
	gw := &gateway{byKey: map[string]string{}}

	attempt := 0
	pay := func() (string, error) {
		attempt++
		// Bước 1: giữ chỗ rồi COMMIT ngay, vì không được giữ transaction trong lúc gọi ra ngoài.
		// Giành lại dòng đang xử lý nếu người giữ đã quá hạn.
		reclaim := `false`
		if variant != "stuck" {
			reclaim = `idempotency_keys.response IS NULL AND idempotency_keys.locked_at < clock_timestamp() - make_interval(secs => $3)`
		} else {
			reclaim += ` AND $3::float8 IS NOT NULL`
		}
		tag, err := pool.Exec(ctx, `
			INSERT INTO idempotency_keys (key, body_hash, locked_at) VALUES ($1, $2, clock_timestamp())
			ON CONFLICT (key) DO UPDATE SET locked_at = clock_timestamp() WHERE `+reclaim,
			key, hash("amount=100"), lease.Seconds())
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() == 0 { // người khác đang giữ, hoặc đã xong
			var resp *string
			if err := pool.QueryRow(ctx, `SELECT response FROM idempotency_keys WHERE key = $1`, key).Scan(&resp); err != nil {
				return "", err
			}
			if resp == nil {
				return "", errProcessing
			}
			return *resp, nil
		}
		// Bước 2: gọi ra ngoài.
		gwKey := ""
		if variant == "gateway-key" {
			gwKey = key
		}
		resp := gw.charge(gwKey, amount)
		if attempt == 1 {
			return "", errCrashed // chết đúng chỗ hiểm: đã trừ tiền, chưa ghi lại
		}
		// Bước 3: lưu câu trả lời.
		_, err = pool.Exec(ctx, `UPDATE idempotency_keys SET response = $2 WHERE key = $1`, key, resp)
		return resp, err
	}

	answer := ""
	for i := range p["retries"] + 1 {
		if i > 0 {
			time.Sleep(lease * 2 / 3)
		}
		resp, err := pay()
		if err != nil && !errors.Is(err, errCrashed) && !errors.Is(err, errProcessing) {
			return lab.Result{}, err
		}
		if err != nil {
			em.Warnf("lần %d: %v", i+1, err)
			continue
		}
		em.Logf("lần %d: 200 OK, %s", i+1, resp)
		answer = resp
		break
	}

	good := answer != "" && gw.charges == 1
	summary := "Đúng: tiền trừ một lần, client cuối cùng cũng có câu trả lời."
	switch {
	case gw.charges > 1:
		summary = fmt.Sprintf("Sai: cổng thanh toán đã trừ tiền %d lần.", gw.charges)
	case answer == "":
		summary = "Sai: tiền đã trừ nhưng client chỉ nhận 409 mãi mãi."
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "charges", Label: "Cổng trừ tiền", Value: float64(gw.charges), Unit: "lần", Bad: gw.charges != 1},
		{Key: "answered", Label: "Client có câu trả lời", Value: b2f(answer != ""), Bad: answer == ""},
		{Key: "attempts", Label: "Số lần client gọi", Value: float64(attempt)},
	}}, nil
}

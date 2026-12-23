// Package skiplocked: chủ đề 09. Làm job queue ngay trên Postgres.
package skiplocked

import (
	"context"
	"embed"
	"errors"
	"fmt"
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
		Topic: "09", ID: "claim", Order: 1, Badge: "Cơ bản",
		Title:       "Nhiều worker cùng lấy việc",
		Description: "Nhiều worker lấy job từ một bảng. Mỗi job phải chạy đúng một lần, và các worker phải chạy song song được.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "workers", Label: "Số worker", Default: 8, Min: 2, Max: 30},
			{Key: "jobs", Label: "Số job", Default: 80, Min: 2, Max: 2000},
			{Key: "work_ms", Label: "Mỗi job chạy (ms)", Default: 10, Min: 1, Max: 200},
		},
		Variants: []lab.Variant{
			{ID: "select-update", Label: "SELECT rồi UPDATE", Kind: "naive"},
			{ID: "for-update", Label: "SELECT ... FOR UPDATE", Kind: "naive", Help: "Không trùng, nhưng các worker xếp hàng chờ nhau"},
			{ID: "skip-locked", Label: "FOR UPDATE SKIP LOCKED", Kind: "solution"},
			{ID: "claim-commit", Label: "Nhận job bằng một câu UPDATE rồi commit ngay", Kind: "solution"},
		},
		Run: runClaim,
	}, lessonFS, "lesson/claim"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "09", ID: "crash", Order: 2, Badge: "Worker chết giữa chừng",
		Title:       "Job kẹt ở trạng thái running",
		Description: "Một số worker chết khi đang chạy job. Job đó có ai làm lại không?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "jobs", Label: "Số job", Default: 20, Min: 5, Max: 200},
			{Key: "crash_every", Label: "Cứ mấy job thì một lần worker chết", Default: 5, Min: 2, Max: 50},
			{Key: "lease_ms", Label: "Hạn giữ job (ms)", Default: 300, Min: 50, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "no-lease", Label: "Đánh dấu running rồi thôi", Kind: "naive"},
			{ID: "hold-tx", Label: "Giữ transaction suốt lúc chạy", Kind: "solution"},
			{ID: "lease", Label: "Nhận job có thời hạn (lease)", Kind: "solution"},
		},
		Run: runCrash,
	}, lessonFS, "lesson/crash"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "09", ID: "cron", Order: 3, Badge: "Advisory lock",
		Title:       "Cron chạy trên nhiều instance",
		Description: "Service có nhiều instance, instance nào cũng có cron gửi báo cáo ngày. Báo cáo phải gửi đúng một lần.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "instances", Label: "Số instance", Default: 3, Min: 2, Max: 10},
			{Key: "job_ms", Label: "Gửi báo cáo mất (ms)", Default: 50, Min: 10, Max: 1000},
			{Key: "skew_ms", Label: "Đồng hồ các instance lệch nhau (ms)", Default: 100, Min: 0, Max: 2000},
		},
		Variants: []lab.Variant{
			{ID: "no-lock", Label: "Không phối hợp", Kind: "naive"},
			{ID: "advisory", Label: "Chỉ dùng advisory lock", Kind: "naive"},
			{ID: "advisory-check", Label: "Advisory lock + kiểm tra đã chạy chưa", Kind: "solution"},
			{ID: "unique-row", Label: "INSERT một dòng cho mỗi ngày", Kind: "solution"},
		},
		Run: runCron,
	}, lessonFS, "lesson/cron"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

const (
	createJobs = `
		CREATE TABLE jobs (
			id           int PRIMARY KEY,
			status       text NOT NULL DEFAULT 'pending',
			locked_until timestamptz
		);
		CREATE INDEX jobs_pending ON jobs (id) WHERE status = 'pending';`
	nextJob = `SELECT id FROM jobs WHERE status = 'pending' ORDER BY id LIMIT 1`
	setDone = `UPDATE jobs SET status = 'done' WHERE id = $1`
	// Nhận job trong một câu lệnh: chọn dòng chưa ai khóa, đổi trạng thái, trả id.
	claimJob = `
		UPDATE jobs SET status = 'running', locked_until = now() + $1 * interval '1 millisecond'
		WHERE id = (
			SELECT id FROM jobs
			WHERE status = 'pending' OR (status = 'running' AND locked_until < now())
			ORDER BY id LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id`
)

func openJobs(ctx context.Context, conns, jobs int) (*pgxpool.Pool, func(), error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "09", int32(conns), nil)
	if err != nil {
		return nil, nil, err
	}
	_, err = pool.Exec(ctx, createJobs+fmt.Sprintf(`INSERT INTO jobs (id) SELECT generate_series(1, %d); ANALYZE jobs`, jobs))
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return pool, cleanup, nil
}

// ---------- bài 1 ----------

// tracker ghi mỗi job đã chạy mấy lần và có tối đa bao nhiêu job chạy cùng lúc.
type tracker struct {
	mu           sync.Mutex
	runs         map[int]int
	active, peak int
	work         time.Duration
}

func (t *tracker) run(id int) {
	t.mu.Lock()
	t.runs[id]++
	t.active++
	t.peak = max(t.peak, t.active)
	t.mu.Unlock()
	time.Sleep(t.work)
	t.mu.Lock()
	t.active--
	t.mu.Unlock()
}

func runClaim(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	workers, jobs := p["workers"], p["jobs"]
	pool, cleanup, err := openJobs(ctx, workers, jobs)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if err := labdb.Warm(ctx, pool, workers); err != nil {
		return lab.Result{}, err
	}
	tr := &tracker{runs: map[int]int{}, work: time.Duration(p["work_ms"]) * time.Millisecond}

	em.Logf("%d worker, %d job, mỗi job %d ms", workers, jobs, p["work_ms"])
	start := time.Now()
	errs := make(chan error, workers)
	for range workers {
		go func() {
			for {
				found, err := claimAndRun(ctx, pool, variant, tr)
				if err != nil || !found {
					errs <- err
					return
				}
			}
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

	total, dup := 0, 0
	for id, n := range tr.runs {
		total += n
		if n > 1 {
			dup++
			if dup == 1 {
				em.Warnf("job %d bị chạy %d lần", id, n)
			}
		}
	}
	em.Logf("Xong sau %.0f ms: %d lượt chạy cho %d job, cao nhất %d job cùng lúc", ms(elapsed), total, jobs, tr.peak)

	once := dup == 0 && len(tr.runs) == jobs
	ok := once && tr.peak >= 2
	summary := "Đúng: mỗi job chạy đúng một lần, các worker chạy song song."
	switch {
	case dup > 0:
		summary = fmt.Sprintf("Sai: %d job bị chạy hơn một lần.", dup)
	case !once:
		summary = fmt.Sprintf("Sai: chỉ %d/%d job được chạy.", len(tr.runs), jobs)
	case !ok:
		summary = fmt.Sprintf("Không trùng, nhưng %d worker chỉ làm được như 1 worker.", workers)
	}
	return lab.Result{OK: ok, Summary: summary, Metrics: []lab.Metric{
		{Key: "runs", Label: "Lượt chạy", Value: float64(total), Bad: total != jobs},
		{Key: "dup", Label: "Job bị chạy trùng", Value: float64(dup), Bad: dup > 0},
		{Key: "peak", Label: "Job chạy cùng lúc (cao nhất)", Value: float64(tr.peak), Bad: tr.peak < 2},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

// claimAndRun lấy một job và chạy. found = false khi không còn job nào để lấy.
func claimAndRun(ctx context.Context, pool *pgxpool.Pool, variant string, tr *tracker) (found bool, err error) {
	var id int
	switch variant {
	case "select-update":
		err = pool.QueryRow(ctx, nextJob).Scan(&id)
		if err == nil { // giữa hai câu lệnh này, worker khác cũng đọc được cùng id
			_, err = pool.Exec(ctx, `UPDATE jobs SET status = 'running' WHERE id = $1`, id)
		}
	case "claim-commit":
		err = pool.QueryRow(ctx, claimJob, 60_000).Scan(&id)
	default:
		lock := ` FOR UPDATE`
		if variant == "skip-locked" {
			lock += ` SKIP LOCKED`
		}
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, nextJob+lock).Scan(&id); err != nil {
				return err
			}
			tr.run(id) // dòng job bị khóa suốt lúc chạy
			_, err := tx.Exec(ctx, setDone, id)
			return err
		})
		return finish(err)
	}
	if err != nil {
		return finish(err)
	}
	tr.run(id)
	_, err = pool.Exec(ctx, setDone, id)
	return finish(err)
}

func finish(err error) (bool, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// ---------- bài 2 ----------

var errCrash = errors.New("worker chết")

func runCrash(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const workers = 4
	jobs := p["jobs"]
	pool, cleanup, err := openJobs(ctx, workers+1, jobs)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()

	var mu sync.Mutex
	runs := map[int]int{}
	var crashes, reruns atomic.Int64
	// work chạy một job. Lần chạy đầu của mỗi job thứ crash_every thì worker chết giữa chừng.
	work := func(id int) error {
		mu.Lock()
		runs[id]++
		n := runs[id]
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		if n > 1 {
			reruns.Add(1)
		} else if id%p["crash_every"] == 0 {
			if crashes.Add(1) == 1 {
				em.Warnf("worker chết khi đang chạy job %d", id)
			}
			return errCrash
		}
		return nil
	}

	// Chạy đến khi mọi job xong, hoặc đã chờ đủ lâu để chắc chắn không ai làm lại nữa.
	limit := time.Duration(p["lease_ms"])*3*time.Millisecond + time.Second
	wctx, stop := context.WithTimeout(ctx, limit)
	defer stop()
	countLeft := func() (left int, err error) {
		return left, pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE status <> 'done'`).Scan(&left)
	}

	start := time.Now()
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for wctx.Err() == nil {
				// Lỗi (worker chết, hết job) thì nghỉ một nhịp rồi lấy job tiếp, như một worker mới được bật lại.
				if err := workOnce(wctx, pool, variant, p["lease_ms"], work); err != nil {
					time.Sleep(10 * time.Millisecond)
				}
			}
		})
	}
	left := jobs
	for left > 0 && wctx.Err() == nil {
		time.Sleep(20 * time.Millisecond)
		if left, err = countLeft(); err != nil {
			break
		}
	}
	elapsed := time.Since(start)
	stop()
	wg.Wait()
	if err != nil {
		return lab.Result{}, err
	}
	if left, err = countLeft(); err != nil {
		return lab.Result{}, err
	}
	em.Logf("Sau %.0f ms: %d job xong, %d job kẹt, %d lần worker chết, %d job được làm lại", ms(elapsed), jobs-left, left, crashes.Load(), reruns.Load())

	summary := "Đúng: job của worker đã chết được worker khác làm lại, không job nào kẹt."
	if left > 0 {
		summary = fmt.Sprintf("Sai: %d job kẹt ở running mãi mãi.", left)
	}
	return lab.Result{OK: left == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "done", Label: "Job đã xong", Value: float64(jobs - left)},
		{Key: "stuck", Label: "Job kẹt", Value: float64(left), Bad: left > 0},
		{Key: "crashes", Label: "Lần worker chết", Value: float64(crashes.Load())},
		{Key: "reruns", Label: "Job được làm lại", Value: float64(reruns.Load())},
		{Key: "ms", Label: "Thời gian", Value: ms(elapsed), Unit: "ms"},
	}}, nil
}

func workOnce(ctx context.Context, pool *pgxpool.Pool, variant string, leaseMs int, work func(int) error) error {
	var id int
	switch variant {
	case "hold-tx":
		conn, err := pool.Acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())
		if err := tx.QueryRow(ctx, nextJob+` FOR UPDATE SKIP LOCKED`).Scan(&id); err != nil {
			return err
		}
		if err := work(id); err != nil {
			// Tiến trình chết thì kết nối TCP đứt; Postgres tự rollback và nhả khóa dòng.
			_ = conn.Conn().Close(context.Background())
			return err
		}
		if _, err := tx.Exec(ctx, setDone, id); err != nil {
			return err
		}
		return tx.Commit(ctx)

	case "lease":
		if err := pool.QueryRow(ctx, claimJob, leaseMs).Scan(&id); err != nil {
			return err
		}

	default: // no-lease: giống claimJob nhưng không có đường quay lại từ running
		if err := pool.QueryRow(ctx, `
			UPDATE jobs SET status = 'running'
			WHERE id = (SELECT id FROM jobs WHERE status = 'pending' ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED)
			RETURNING id`).Scan(&id); err != nil {
			return err
		}
	}
	if err := work(id); err != nil {
		return err // chết: không ai chạy tới dòng setDone
	}
	_, err := pool.Exec(ctx, setDone, id)
	return err
}

// ---------- bài 3 ----------

const (
	cronLockKey = 9001 // số tùy chọn, mỗi loại việc một số
	reportDay   = "2026-12-23"
)

func runCron(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n := p["instances"]
	pool, cleanup, err := labdb.Sandbox(ctx, "09", int32(n), nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `CREATE TABLE report_runs (day date PRIMARY KEY, sent_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return lab.Result{}, err
	}
	if err := labdb.Warm(ctx, pool, n); err != nil {
		return lab.Result{}, err
	}

	var sent atomic.Int64
	send := func(who int) {
		em.Logf("instance %d gửi báo cáo", who)
		time.Sleep(time.Duration(p["job_ms"]) * time.Millisecond)
		sent.Add(1)
	}

	errs := make(chan error, n)
	for i := range n {
		go func() {
			time.Sleep(time.Duration(i*p["skew_ms"]) * time.Millisecond) // đồng hồ lệch nên tới giờ không cùng lúc
			errs <- cronTick(ctx, pool, variant, func() { send(i + 1) }, func(why string) { em.Logf("instance %d bỏ qua: %s", i+1, why) })
		}()
	}
	var all error
	for range n {
		all = errors.Join(all, <-errs)
	}
	if all != nil {
		return lab.Result{}, all
	}

	got := sent.Load()
	summary := "Đúng: báo cáo gửi đúng một lần."
	if got != 1 {
		summary = fmt.Sprintf("Sai: báo cáo bị gửi %d lần.", got)
	}
	return lab.Result{OK: got == 1, Summary: summary, Metrics: []lab.Metric{
		{Key: "instances", Label: "Số instance", Value: float64(n)},
		{Key: "sent", Label: "Số lần gửi báo cáo", Value: float64(got), Bad: got != 1},
	}}, nil
}

func cronTick(ctx context.Context, pool *pgxpool.Pool, variant string, send func(), skip func(string)) error {
	switch variant {
	case "no-lock":
		send()
		return nil

	case "unique-row":
		tag, err := pool.Exec(ctx, `INSERT INTO report_runs (day) VALUES ($1) ON CONFLICT DO NOTHING`, reportDay)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			skip("đã có dòng của hôm nay")
			return nil
		}
		send()
		return nil
	}

	// Khóa gắn với transaction: commit, rollback hay đứt kết nối đều tự nhả.
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var got bool
		if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, cronLockKey).Scan(&got); err != nil {
			return err
		}
		if !got {
			skip("instance khác đang giữ khóa")
			return nil
		}
		if variant == "advisory-check" {
			var done bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM report_runs WHERE day = $1)`, reportDay).Scan(&done); err != nil {
				return err
			}
			if done {
				skip("hôm nay đã gửi rồi")
				return nil
			}
		}
		send()
		if variant == "advisory-check" {
			_, err := tx.Exec(ctx, `INSERT INTO report_runs (day) VALUES ($1)`, reportDay)
			return err
		}
		return nil
	})
}

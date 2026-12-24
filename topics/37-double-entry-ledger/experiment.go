// Package ledger: chủ đề 37. Sổ cái bút toán kép: tiền không tự sinh ra hay mất đi, và số dư đọc nhanh mà vẫn đúng.
package ledger

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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
		Topic: "37", ID: "double-entry", Order: 1, Badge: "Cơ bản",
		Title:       "Tiền biến đâu mất?",
		Description: "Chuyển tiền giữa các ví. Thỉnh thoảng server chết giữa chừng, thỉnh thoảng code tính sai phí.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "transfers", Label: "Số lần chuyển", Default: 400, Min: 50, Max: 5000},
			{Key: "crash_every", Label: "Cứ mấy lần thì server chết một lần", Default: 40, Min: 5, Max: 50},
			{Key: "bug_every", Label: "Cứ mấy lần thì tính sai phí một lần", Default: 25, Min: 5, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "two-updates", Label: "Hai câu UPDATE số dư", Kind: "naive"},
			{ID: "tx", Label: "Hai UPDATE trong một transaction", Kind: "naive"},
			{ID: "ledger", Label: "Bút toán kép, tổng phải bằng 0", Kind: "solution"},
		},
		Run: runDoubleEntry,
	}, lessonFS, "lesson/double-entry"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "37", ID: "snapshot", Order: 2, Badge: "Đọc số dư nhanh",
		Title:       "Cộng lại 300.000 dòng để biết số dư",
		Description: "Số dư là tổng mọi bút toán. Chụp lại số dư theo mốc cho nhanh, nhưng mốc đặt sai thì mất tiền.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "entries", Label: "Số bút toán đã có", Default: 300000, Min: 50000, Max: 2000000},
		},
		Variants: []lab.Variant{
			{ID: "sum-all", Label: "Cộng lại từ đầu mỗi lần", Kind: "naive"},
			{ID: "snapshot-race", Label: "Chụp số dư tới id lớn nhất", Kind: "naive"},
			{ID: "snapshot-lock", Label: "Chờ người đang ghi rồi mới chụp", Kind: "solution"},
		},
		Run: runSnapshot,
	}, lessonFS, "lesson/snapshot"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// ---------- bài 1 ----------

const (
	wallets = 10
	opening = 1_000_000 // số dư ban đầu mỗi ví
	amount  = 10_000
	fee     = 1_000
	bank    = 0 // tài khoản đối ứng: tiền vào ví thì phải ra từ đây
)

const ledgerSchema = `
CREATE TABLE journals (id bigserial PRIMARY KEY, note text NOT NULL);
CREATE TABLE entries (
	id         bigserial PRIMARY KEY,
	journal_id bigint NOT NULL REFERENCES journals,
	account_id int    NOT NULL,
	amount     bigint NOT NULL CHECK (amount <> 0)
);
-- Kiểm tra lúc COMMIT, khi mọi dòng của bút toán đã vào đủ.
CREATE FUNCTION check_balanced() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	IF (SELECT sum(amount) FROM entries WHERE journal_id = NEW.journal_id) <> 0 THEN
		RAISE EXCEPTION 'bút toán % không cân', NEW.journal_id;
	END IF;
	RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER balanced AFTER INSERT ON entries
	DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_balanced();
-- Sai thì ghi thêm bút toán đảo, không sửa lịch sử.
CREATE FUNCTION no_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'sổ cái chỉ được ghi thêm'; END $$;
CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON entries
	FOR EACH ROW EXECUTE FUNCTION no_change();`

var errCrash = errors.New("server chết giữa chừng")

type leg struct {
	account int
	amount  int64
}

// post ghi một bút toán gồm nhiều dòng. crash: chết sau dòng đầu tiên.
func post(ctx context.Context, pool *pgxpool.Pool, note string, legs []leg, crash bool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO journals (note) VALUES ($1) RETURNING id`, note).Scan(&id); err != nil {
			return err
		}
		for i, l := range legs {
			if i == 1 && crash {
				return errCrash
			}
			if _, err := tx.Exec(ctx, `INSERT INTO entries (journal_id, account_id, amount) VALUES ($1, $2, $3)`, id, l.account, l.amount); err != nil {
				return err
			}
		}
		return nil
	})
}

func runDoubleEntry(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "37", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if variant == "ledger" {
		if _, err := pool.Exec(ctx, ledgerSchema); err != nil {
			return lab.Result{}, err
		}
		for w := 1; w <= wallets; w++ {
			if err := post(ctx, pool, "nạp tiền ban đầu", []leg{{bank, -opening}, {w, opening}}, false); err != nil {
				return lab.Result{}, err
			}
		}
	} else if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE wallets (id int PRIMARY KEY, balance bigint NOT NULL);
		INSERT INTO wallets SELECT i, %d FROM generate_series(1, %d) i`, opening, wallets)); err != nil {
		return lab.Result{}, err
	}

	const upd = `UPDATE wallets SET balance = balance + $2 WHERE id = $1`
	var crashes, bugs, rejected int
	for i := 1; i <= p["transfers"]; i++ {
		from, to := 1+i%wallets, 1+(i+3)%wallets
		crash, bug := i%p["crash_every"] == 0, i%p["bug_every"] == 0
		if crash {
			bug = false
			crashes++
		}
		credit := int64(amount)
		if bug {
			bugs++
			credit -= fee // trừ phí của người nhận mà quên ghi phí đi về đâu
		}
		var err error
		switch variant {
		case "two-updates":
			if _, err = pool.Exec(ctx, upd, from, -amount); err == nil && !crash {
				_, err = pool.Exec(ctx, upd, to, credit)
			}
		case "tx":
			err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				if _, err := tx.Exec(ctx, upd, from, -amount); err != nil {
					return err
				}
				if crash {
					return errCrash // transaction dở dang tự hủy
				}
				_, err := tx.Exec(ctx, upd, to, credit)
				return err
			})
		default:
			err = post(ctx, pool, "chuyển tiền", []leg{{from, -amount}, {to, credit}}, crash)
			if bug && err != nil && strings.Contains(err.Error(), "không cân") {
				if rejected++; rejected == 1 {
					em.Logf("Database từ chối: %v", err)
				}
				err = nil
			}
		}
		if err != nil && !errors.Is(err, errCrash) {
			return lab.Result{}, err
		}
	}

	total := `SELECT sum(balance) FROM wallets`
	if variant == "ledger" {
		total = `SELECT sum(amount) FROM entries WHERE account_id <> 0`
	}
	var sum int64
	if err := pool.QueryRow(ctx, total).Scan(&sum); err != nil {
		return lab.Result{}, err
	}
	lost := wallets*opening - sum
	em.Logf("%d lần server chết, %d lần tính sai phí. Tổng tiền trong ví: %d, đáng lẽ %d", crashes, bugs, sum, wallets*opening)
	good := lost == 0
	summary := fmt.Sprintf("Đúng: không thiếu đồng nào, %d bút toán sai bị chặn ngay lúc ghi.", rejected)
	if !good {
		summary = fmt.Sprintf("Sai: %d đồng biến mất, và không có gì cho biết mất ở lần chuyển nào.", lost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Tiền biến mất", Value: float64(lost), Unit: "đồng", Bad: !good},
		{Key: "crashes", Label: "Lần server chết", Value: float64(crashes)},
		{Key: "bugs", Label: "Lần tính sai phí", Value: float64(bugs)},
		{Key: "rejected", Label: "Bút toán sai bị chặn", Value: float64(rejected)},
	}}, nil
}

// ---------- bài 2 ----------

var buffersRe = regexp.MustCompile(`shared(?: hit=(\d+))?(?: read=(\d+))?`)

// readCost chạy câu đọc số dư, trả số dư, số trang phải đọc và thời gian.
func readCost(ctx context.Context, pool *pgxpool.Pool, sql string) (balance int64, pages int, took time.Duration, err error) {
	rows, err := pool.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, SUMMARY OFF) "+sql)
	if err != nil {
		return 0, 0, 0, err
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, 0, 0, err
	}
	for _, l := range lines { // dòng Buffers đầu tiên là của nút ngoài cùng, đã gồm mọi nút con
		if m := buffersRe.FindStringSubmatch(l); strings.Contains(l, "Buffers:") && m != nil {
			hit, _ := strconv.Atoi(m[1])
			read, _ := strconv.Atoi(m[2])
			pages = hit + read
			break
		}
	}
	t := time.Now()
	err = pool.QueryRow(ctx, sql).Scan(&balance)
	return balance, pages, time.Since(t), err
}

func runSnapshot(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "37", 6, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE accounts (id int PRIMARY KEY, snap_id bigint NOT NULL DEFAULT 0, snap_balance bigint NOT NULL DEFAULT 0);
		INSERT INTO accounts (id) VALUES (1);
		CREATE TABLE entries (id bigserial PRIMARY KEY, account_id int NOT NULL, amount bigint NOT NULL);
		INSERT INTO entries (account_id, amount) SELECT 1, 1 + i %% 100 FROM generate_series(1, %d) i;
		CREATE INDEX entries_account ON entries (account_id, id) INCLUDE (amount)`, p["entries"])); err != nil {
		return lab.Result{}, err
	}
	if _, err := pool.Exec(ctx, `VACUUM ANALYZE entries`); err != nil {
		return lab.Result{}, err
	}

	locked := variant == "snapshot-lock"
	add := func(name string, amount int64, inserted chan<- struct{}, commit <-chan struct{}) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if locked { // người ghi không chặn nhau (SHARE), chỉ chặn người chụp
				if _, err := tx.Exec(ctx, `SELECT 1 FROM accounts WHERE id = 1 FOR SHARE`); err != nil {
					return err
				}
			}
			var id int64
			if err := tx.QueryRow(ctx, `INSERT INTO entries (account_id, amount) VALUES (1, $1) RETURNING id`, amount).Scan(&id); err != nil {
				return err
			}
			em.Logf("%s: ghi bút toán id %d, %d đồng, chưa commit", name, id, amount)
			close(inserted)
			select {
			case <-commit:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}
	// Lan ghi trước (id nhỏ hơn) nhưng commit sau. Minh ghi sau mà commit trước.
	// Dùng tín hiệu thay vì chờ theo đồng hồ, để máy bận đến đâu thứ tự vẫn đúng.
	lanIn, lanCommit := make(chan struct{}), make(chan struct{})
	letLanCommit := sync.OnceFunc(func() { close(lanCommit) })
	defer letLanCommit()
	now := make(chan struct{})
	close(now)
	lan := make(chan error, 1)
	go func() { lan <- add("Lan", 500_000, lanIn, lanCommit) }()
	select {
	case <-lanIn:
	case err := <-lan:
		return lab.Result{}, errors.Join(err, errors.New("người ghi đầu tiên dừng trước khi ghi xong"))
	}
	if err := add("Minh", 200_000, make(chan struct{}), now); err != nil {
		letLanCommit()
		return lab.Result{}, errors.Join(err, <-lan)
	}
	em.Log("Minh: đã commit. Lan thì chưa")

	if locked { // người chụp sẽ đứng chờ Lan, nên Lan phải tự commit
		time.AfterFunc(300*time.Millisecond, letLanCommit)
	}
	snapErr := func() error {
		if variant == "sum-all" {
			return nil
		}
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if locked { // chờ mọi người đang ghi dở commit xong
				if _, err := tx.Exec(ctx, `SELECT 1 FROM accounts WHERE id = 1 FOR UPDATE`); err != nil {
					return err
				}
			}
			var id, bal int64
			if err := tx.QueryRow(ctx, `
				UPDATE accounts SET (snap_id, snap_balance) =
					(SELECT max(id), sum(amount) FROM entries WHERE account_id = 1)
				WHERE id = 1 RETURNING snap_id, snap_balance`).Scan(&id, &bal); err != nil {
				return err
			}
			em.Logf("Chụp số dư: %d, tính tới bút toán id %d", bal, id)
			return nil
		})
	}()
	letLanCommit()
	if err := errors.Join(snapErr, <-lan); err != nil {
		return lab.Result{}, err
	}
	em.Log("Lan: đã commit")

	const sumAll = `SELECT sum(amount)::bigint FROM entries WHERE account_id = 1`
	truth, pages, took, err := readCost(ctx, pool, sumAll)
	if err != nil {
		return lab.Result{}, err
	}
	got := truth
	if variant != "sum-all" {
		got, pages, took, err = readCost(ctx, pool, `
			SELECT a.snap_balance + coalesce((SELECT sum(amount) FROM entries e
				WHERE e.account_id = a.id AND e.id > a.snap_id), 0)::bigint
			FROM accounts a WHERE a.id = 1`)
		if err != nil {
			return lab.Result{}, err
		}
	}
	missing, slow := truth-got, pages > 100
	summary := fmt.Sprintf("Đúng: số dư khớp từng đồng, chỉ đọc %d trang.", pages)
	switch {
	case missing != 0:
		summary = fmt.Sprintf("Sai: thiếu %d đồng của Lan, và mọi lần đọc sau này đều thiếu.", missing)
	case slow:
		summary = fmt.Sprintf("Đúng nhưng chậm: đọc %d trang cho một con số, và lịch sử càng dài càng chậm.", pages)
	}
	return lab.Result{OK: missing == 0 && !slow, Summary: summary, Metrics: []lab.Metric{
		{Key: "missing", Label: "Số dư bị thiếu", Value: float64(missing), Unit: "đồng", Bad: missing != 0},
		{Key: "pages", Label: "Trang phải đọc", Value: float64(pages), Bad: slow},
		{Key: "ms", Label: "Thời gian đọc số dư", Value: ms(took), Unit: "ms", Bad: slow},
	}}, nil
}

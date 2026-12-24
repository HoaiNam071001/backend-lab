// Package saga: chủ đề 25. Một việc trải qua nhiều dịch vụ, không có transaction chung: lỗi giữa chừng thì hoàn lại thế nào.
package saga

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "25", ID: "order", Order: 1, Badge: "Cơ bản",
		Title:       "Trừ tiền rồi mới biết không giao được",
		Description: "Đặt hàng qua ba dịch vụ: giữ kho, trừ tiền, tạo vận đơn. Bước ba lỗi, hoặc server chết giữa chừng.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "orders", Label: "Số đơn", Default: 200, Min: 30, Max: 2000},
			{Key: "fail_every", Label: "Cứ mấy đơn thì một đơn không giao được", Default: 10, Min: 3, Max: 30},
			{Key: "crash_every", Label: "Cứ mấy đơn thì server chết một lần", Default: 25, Min: 4, Max: 30},
		},
		Variants: []lab.Variant{
			{ID: "no-undo", Label: "Lỗi thì báo lỗi, thế thôi", Kind: "naive"},
			{ID: "undo-in-code", Label: "Hoàn lại ngay trong code", Kind: "naive"},
			{ID: "saga-log", Label: "Saga có nhật ký, chết thì chạy tiếp", Kind: "solution"},
		},
		Run: runOrder,
	}, lessonFS, "lesson/order"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "25", ID: "undo", Order: 2, Badge: "Hoàn tiền cho đúng",
		Title:       "Lệnh hoàn tiền tới hai lần, hoặc tới trước lệnh trừ",
		Description: "Mạng chậm và gửi lại làm message đến trùng, đến ngược thứ tự. Mọi đơn đều đã hủy: không ai được mất hay lời đồng nào.",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "orders", Label: "Số đơn bị hủy", Default: 90, Min: 30, Max: 1500},
		},
		Variants: []lab.Variant{
			{ID: "blind", Label: "Nhận lệnh hoàn là cộng tiền", Kind: "naive"},
			{ID: "check-charge", Label: "Chỉ hoàn nếu đã trừ và chưa hoàn", Kind: "naive"},
			{ID: "tombstone", Label: "Chưa trừ thì ghi dấu đã hủy", Kind: "solution"},
		},
		Run: runUndo,
	}, lessonFS, "lesson/undo"))
}

// ---------- bài 1 ----------

const price = 100

var (
	errNoShip = errors.New("địa chỉ ngoài vùng giao hàng")
	errCrash  = errors.New("server chết")
)

// shop gồm ba dịch vụ. Mỗi dịch vụ chỉ có transaction của riêng mình, không ai thấy transaction của ai.
type shop struct {
	pool      *pgxpool.Pool
	failEvery int
}

var effects = map[string]string{
	"reserve": `UPDATE stock SET n = n - 1`,
	"release": `UPDATE stock SET n = n + 1`,
	"charge":  `UPDATE wallet SET balance = balance - 100`,
	"refund":  `UPDATE wallet SET balance = balance + 100`,
	"ship":    `INSERT INTO shipments VALUES ($1)`,
}

// do nhờ một dịch vụ làm một việc. Gọi lại bao nhiêu lần cũng chỉ có tác dụng một lần: dịch vụ ghi nhớ
// (đơn, việc) trong cùng transaction với tác dụng (chủ đề 19).
func (s *shop) do(ctx context.Context, order int, action string) error {
	if action == "ship" && order%s.failEvery == 0 {
		return errNoShip
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO done (order_id, action) VALUES ($1, $2) ON CONFLICT DO NOTHING`, order, action)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		var args []any
		if action == "ship" {
			args = append(args, order)
		}
		_, err = tx.Exec(ctx, effects[action], args...)
		return err
	})
}

// flow là toàn bộ saga: đang ở bước nào, xong thì đi đâu, lỗi thì đi đâu. Các bước hoàn lại không có đường lỗi:
// chúng phải được thử tới khi xong.
var flow = map[string]struct{ ok, fail string }{
	"reserve": {"charge", "cancelled"},
	"charge":  {"ship", "release"},
	"ship":    {"completed", "refund"},
	"refund":  {"release", ""},
	"release": {"cancelled", ""},
}

// advance chạy saga từ bước đang ghi trong nhật ký tới khi kết thúc.
func (s *shop) advance(ctx context.Context, order int, crash bool) error {
	for {
		var step string
		if err := s.pool.QueryRow(ctx, `SELECT step FROM sagas WHERE order_id = $1`, order).Scan(&step); err != nil {
			return err
		}
		next, running := flow[step]
		if !running {
			return nil // completed hoặc cancelled
		}
		err := s.do(ctx, order, step)
		if crash && step == "charge" {
			return errCrash // tệ nhất: tiền đã trừ mà nhật ký chưa kịp ghi
		}
		to := next.ok
		if err != nil {
			if !errors.Is(err, errNoShip) {
				return err
			}
			to = next.fail
		}
		if _, err := s.pool.Exec(ctx, `UPDATE sagas SET step = $2 WHERE order_id = $1`, order, to); err != nil {
			return err
		}
	}
}

func (s *shop) inCode(ctx context.Context, order int, crash, undo bool) error {
	for _, step := range []string{"reserve", "charge"} {
		if err := s.do(ctx, order, step); err != nil {
			return err
		}
	}
	if crash {
		return errCrash
	}
	err := s.do(ctx, order, "ship")
	if errors.Is(err, errNoShip) && undo {
		return errors.Join(s.do(ctx, order, "refund"), s.do(ctx, order, "release"))
	}
	if errors.Is(err, errNoShip) {
		return nil // trả lỗi cho khách, và quên mất những gì đã làm
	}
	return err
}

func runOrder(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "25", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, `
		CREATE TABLE stock (n int NOT NULL);
		CREATE TABLE wallet (balance int NOT NULL);
		CREATE TABLE shipments (order_id int PRIMARY KEY);
		CREATE TABLE done (order_id int, action text, PRIMARY KEY (order_id, action));
		CREATE TABLE sagas (order_id int PRIMARY KEY, step text NOT NULL);
		INSERT INTO stock VALUES (0);
		INSERT INTO wallet VALUES (0)`); err != nil {
		return lab.Result{}, err
	}
	s := &shop{pool: pool, failEvery: p["fail_every"]}
	crashes := 0
	for o := 1; o <= p["orders"]; o++ {
		crash := o%p["crash_every"] == 0
		if variant == "saga-log" {
			if _, err = pool.Exec(ctx, `INSERT INTO sagas VALUES ($1, 'reserve')`, o); err == nil {
				err = s.advance(ctx, o, crash)
			}
		} else {
			err = s.inCode(ctx, o, crash, variant == "undo-in-code")
		}
		if errors.Is(err, errCrash) {
			crashes++
		} else if err != nil {
			return lab.Result{}, err
		}
	}
	if variant == "saga-log" { // tiến trình khôi phục, chạy lúc bật lại và định kỳ sau đó
		rows, err := pool.Query(ctx, `SELECT order_id FROM sagas WHERE step NOT IN ('completed', 'cancelled') ORDER BY order_id`)
		if err != nil {
			return lab.Result{}, err
		}
		stuck, err := pgx.CollectRows(rows, pgx.RowTo[int])
		if err != nil {
			return lab.Result{}, err
		}
		em.Logf("Khôi phục: %d saga dở dang trong nhật ký, chạy tiếp từng cái", len(stuck))
		for _, o := range stuck {
			if err := s.advance(ctx, o, false); err != nil {
				return lab.Result{}, err
			}
		}
	}

	// Tiền và kho phải khớp với số đơn thật sự được giao.
	var shipped, stock, balance int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM shipments), (SELECT n FROM stock), (SELECT balance FROM wallet)`).Scan(&shipped, &stock, &balance); err != nil {
		return lab.Result{}, err
	}
	paid, held := -balance/price, -stock
	em.Logf("%d lần server chết. Giao %d đơn, thu tiền %d đơn, trừ kho %d món", crashes, shipped, paid, held)
	good := paid == shipped && held == shipped
	summary := fmt.Sprintf("Đúng: %d đơn giao thành công, mọi đơn còn lại được hoàn đủ tiền và hàng.", shipped)
	if !good {
		summary = fmt.Sprintf("Sai: %d khách mất tiền mà không có hàng.", paid-shipped)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "shipped", Label: "Đơn được giao", Value: float64(shipped)},
		{Key: "lost_money", Label: "Mất tiền không có hàng", Value: float64(paid - shipped), Unit: "khách", Bad: paid != shipped},
		{Key: "stuck_stock", Label: "Hàng bị giữ oan", Value: float64(held - shipped), Unit: "món", Bad: held != shipped},
		{Key: "crashes", Label: "Lần server chết", Value: float64(crashes)},
	}}, nil
}

// ---------- bài 2 ----------

// wallet là dịch vụ ví, nhận message charge và refund.
type walletService struct {
	pool    *pgxpool.Pool
	variant string
}

func (w *walletService) handle(ctx context.Context, order int, msg string) error {
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		move := func(amount int) error {
			_, err := tx.Exec(ctx, `UPDATE wallets SET balance = balance + $2 WHERE id = $1`, order, amount)
			return err
		}
		if w.variant == "blind" {
			if msg == "charge" {
				return move(-price)
			}
			return move(price)
		}
		if msg == "charge" {
			// Đã có dòng nào cho đơn này (kể cả dấu đã hủy) thì thôi.
			tag, err := tx.Exec(ctx, `INSERT INTO payments VALUES ($1, 'charged') ON CONFLICT DO NOTHING`, order)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			return move(-price)
		}
		tag, err := tx.Exec(ctx, `UPDATE payments SET status = 'refunded' WHERE order_id = $1 AND status = 'charged'`, order)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			return move(price)
		}
		if w.variant == "tombstone" {
			// Chưa thấy lệnh trừ: để lại dấu, lệnh trừ tới sau sẽ vấp phải nó.
			_, err = tx.Exec(ctx, `INSERT INTO payments VALUES ($1, 'cancelled') ON CONFLICT DO NOTHING`, order)
		}
		return err
	})
}

func runUndo(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "25", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE wallets (id int PRIMARY KEY, balance int NOT NULL);
		CREATE TABLE payments (order_id int PRIMARY KEY, status text NOT NULL);
		INSERT INTO wallets SELECT i, 0 FROM generate_series(1, %d) i`, p["orders"])); err != nil {
		return lab.Result{}, err
	}
	// Mỗi đơn có ví riêng để nhìn rõ. Cuối cùng ví nào cũng phải về 0, vì đơn nào cũng bị hủy.
	arrivals := [][]string{
		{"charge", "refund"},           // bình thường
		{"charge", "refund", "refund"}, // lệnh hoàn bị gửi lại
		{"refund", "charge"},           // lệnh trừ kẹt trên mạng, tới sau lệnh hoàn
	}
	w := &walletService{pool: pool, variant: variant}
	for o := 1; o <= p["orders"]; o++ {
		for _, msg := range arrivals[o%len(arrivals)] {
			if err := w.handle(ctx, o, msg); err != nil {
				return lab.Result{}, err
			}
		}
	}
	names := []string{"đúng thứ tự", "hoàn tới hai lần", "hoàn tới trước"}
	rows, err := pool.Query(ctx, `SELECT id % 3, count(*) FILTER (WHERE balance < 0), count(*) FILTER (WHERE balance > 0) FROM wallets GROUP BY 1 ORDER BY 1`)
	if err != nil {
		return lab.Result{}, err
	}
	var kind, neg, pos, lost, gained int
	if _, err := pgx.ForEachRow(rows, []any{&kind, &neg, &pos}, func() error {
		em.Logf("%s: %d ví bị trừ oan, %d ví được cộng thừa", names[kind], neg, pos)
		lost += neg
		gained += pos
		return nil
	}); err != nil {
		return lab.Result{}, err
	}
	good := lost == 0 && gained == 0
	summary := fmt.Sprintf("Đúng: cả %d ví về đúng số dư ban đầu.", p["orders"])
	if gained > 0 {
		summary = fmt.Sprintf("Sai: %d khách được hoàn tiền hai lần, cửa hàng chịu lỗ.", gained)
	} else if lost > 0 {
		summary = fmt.Sprintf("Sai: %d khách bị trừ tiền cho đơn đã hủy.", lost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "lost", Label: "Khách bị trừ oan", Value: float64(lost), Bad: lost > 0},
		{Key: "gained", Label: "Khách được hoàn thừa", Value: float64(gained), Bad: gained > 0},
	}}, nil
}

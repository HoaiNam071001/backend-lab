// Package reconciliation: chủ đề 28. So khớp hai nguồn dữ liệu: tìm đủ sai lệch, và không báo nhầm.
package reconciliation

import (
	"context"
	"embed"
	"fmt"
	"math/rand/v2"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "28", ID: "detect", Order: 1, Badge: "Tìm sai lệch",
		Title:       "Tổng khớp mà vẫn sai",
		Description: "Hệ thống của mình và cổng thanh toán có cùng tổng tiền, cùng số giao dịch. Vậy là khớp?",
		Needs:       []string{"postgres"},
		Params: []lab.Param{
			{Key: "rows", Label: "Số giao dịch", Default: 100000, Min: 20000, Max: 500000},
			{Key: "errors", Label: "Số sai lệch mỗi loại", Default: 4, Min: 2, Max: 20},
			{Key: "bucket", Label: "Mỗi nhóm bao nhiêu giao dịch", Help: "Chỉ dùng cho bản so theo nhóm", Default: 1000, Min: 100, Max: 10000},
		},
		Variants: []lab.Variant{
			{ID: "totals", Label: "So tổng tiền và số dòng", Kind: "naive"},
			{ID: "row-by-row", Label: "So từng giao dịch", Kind: "solution"},
			{ID: "buckets", Label: "So theo nhóm, nhóm nào lệch mới mở ra", Kind: "solution"},
		},
		Run: runDetect,
	}, lessonFS, "lesson/detect"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "28", ID: "timing", Order: 2, Badge: "Báo nhầm",
		Title:       "Sáng nào cũng 200 cảnh báo, và không cái nào thật",
		Description: "Bên kia ghi nhận trễ vài phút, và dùng múi giờ khác. So không đúng lúc thì toàn báo nhầm. (Mô phỏng thời gian ảo)",
		Params: []lab.Param{
			{Key: "per_hour", Label: "Giao dịch mỗi giờ", Default: 600, Min: 100, Max: 5000},
			{Key: "lag_min", Label: "Bên kia ghi trễ tối đa (phút)", Default: 15, Min: 5, Max: 25},
			{Key: "real", Label: "Số giao dịch mất thật", Default: 5, Min: 1, Max: 50},
		},
		Variants: []lab.Variant{
			{ID: "now", Label: "So mọi thứ tới giây này", Kind: "naive"},
			{ID: "by-day", Label: "So theo ngày của từng bên", Kind: "naive"},
			{ID: "cutoff", Label: "Chỉ so giao dịch đã đủ cũ", Kind: "solution"},
			{ID: "recheck", Label: "Lệch thì chờ rồi kiểm tra lại", Kind: "solution"},
		},
		Run: runTiming,
	}, lessonFS, "lesson/timing"))
}

// ---------- bài 1 ----------

// diffs đếm sai lệch theo loại. Mỗi loại có cách xử lý khác nhau, nên phải tách ra.
type diffs struct{ onlyOurs, onlyTheirs, amount int }

func (d diffs) total() int { return d.onlyOurs + d.onlyTheirs + d.amount }

// compare so hai tập giao dịch theo id.
func compare(ours, theirs map[int]int64, d *diffs) {
	for id, a := range ours {
		b, ok := theirs[id]
		switch {
		case !ok:
			d.onlyOurs++
		case a != b:
			d.amount++
		}
	}
	for id := range theirs {
		if _, ok := ours[id]; !ok {
			d.onlyTheirs++
		}
	}
}

func fetch(ctx context.Context, pool *pgxpool.Pool, table string, from, to int) (map[int]int64, error) {
	rows, err := pool.Query(ctx, `SELECT id, amount FROM `+table+` WHERE id >= $1 AND id < $2`, from, to)
	if err != nil {
		return nil, err
	}
	out := map[int]int64{}
	var id int
	var amount int64
	_, err = pgx.ForEachRow(rows, []any{&id, &amount}, func() error { out[id] = amount; return nil })
	return out, err
}

// fingerprints trả dấu vân tay của từng nhóm: tổng các hash, nên không phụ thuộc thứ tự dòng.
func fingerprints(ctx context.Context, pool *pgxpool.Pool, table string, size int) (map[int]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT id / $1, sum(hashtextextended(id || ':' || amount, 0)::numeric)::text
		FROM `+table+` GROUP BY 1`, size)
	if err != nil {
		return nil, err
	}
	out := map[int]string{}
	var bucket int
	var sum string
	_, err = pgx.ForEachRow(rows, []any{&bucket, &sum}, func() error { out[bucket] = sum; return nil })
	return out, err
}

func runDetect(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	pool, cleanup, err := labdb.Sandbox(ctx, "28", 2, nil)
	if err != nil {
		return lab.Result{}, err
	}
	defer cleanup()
	n, k := p["rows"], p["errors"]
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE ours (id int PRIMARY KEY, amount bigint NOT NULL);
		INSERT INTO ours SELECT i, 10000 + (i %% 50) * 1000 FROM generate_series(1, %d) i;
		CREATE TABLE theirs (LIKE ours INCLUDING ALL);
		INSERT INTO theirs SELECT * FROM ours`, n)); err != nil {
		return lab.Result{}, err
	}
	// Ba loại sai lệch, chọn sao cho bù trừ nhau: id cách nhau bội của 50 thì cùng số tiền.
	for i := range k {
		at := (i + 1) * (n / (k + 1)) / 50 * 50
		if _, err := pool.Exec(ctx, fmt.Sprintf(`
			DELETE FROM theirs WHERE id = %d;
			DELETE FROM ours   WHERE id = %d;
			UPDATE theirs SET amount = amount + CASE WHEN %d %% 2 = 0 THEN 500 ELSE -500 END WHERE id = %d`,
			at, at+50, i, at+7)); err != nil {
			return lab.Result{}, err
		}
	}
	if k%2 == 1 { // số lẻ thì còn dư 500, bù vào một dòng đã lệch sẵn
		if _, err := pool.Exec(ctx, `UPDATE theirs SET amount = amount - 500 WHERE id = $1`, (n/(k+1))/50*50+7); err != nil {
			return lab.Result{}, err
		}
	}
	injected := 3 * k
	if k%2 == 1 {
		injected-- // dòng vừa bù trở về đúng
	}

	var found diffs
	moved := 0 // số dòng phải kéo về từ hai hệ thống
	switch variant {
	case "totals":
		for _, t := range []string{"ours", "theirs"} {
			var cnt int
			var sum int64
			if err := pool.QueryRow(ctx, `SELECT count(*), sum(amount) FROM `+t).Scan(&cnt, &sum); err != nil {
				return lab.Result{}, err
			}
			moved++
			em.Logf("%-6s: %d giao dịch, tổng %d đồng", t, cnt, sum)
		}
	case "row-by-row":
		a, err := fetch(ctx, pool, "ours", 0, n+1)
		if err != nil {
			return lab.Result{}, err
		}
		b, err := fetch(ctx, pool, "theirs", 0, n+1)
		if err != nil {
			return lab.Result{}, err
		}
		moved = len(a) + len(b)
		compare(a, b, &found)
	case "buckets":
		size := p["bucket"]
		a, err := fingerprints(ctx, pool, "ours", size)
		if err != nil {
			return lab.Result{}, err
		}
		b, err := fingerprints(ctx, pool, "theirs", size)
		if err != nil {
			return lab.Result{}, err
		}
		moved = len(a) + len(b)
		opened := 0
		for g := 0; g <= n/size; g++ {
			if a[g] == b[g] {
				continue
			}
			opened++
			x, err := fetch(ctx, pool, "ours", g*size, (g+1)*size)
			if err != nil {
				return lab.Result{}, err
			}
			y, err := fetch(ctx, pool, "theirs", g*size, (g+1)*size)
			if err != nil {
				return lab.Result{}, err
			}
			moved += len(x) + len(y)
			compare(x, y, &found)
		}
		em.Logf("%d nhóm, chỉ %d nhóm lệch phải mở ra xem", len(a), opened)
	}
	if variant != "totals" {
		em.Logf("Chỉ mình có: %d. Chỉ bên kia có: %d. Lệch số tiền: %d", found.onlyOurs, found.onlyTheirs, found.amount)
	}
	good := found.total() == injected
	summary := fmt.Sprintf("Đúng: tìm đủ %d sai lệch, phải kéo về %d dòng.", injected, moved)
	if !good {
		summary = fmt.Sprintf("Sai: báo khớp hoàn toàn, trong khi có %d giao dịch sai.", injected-found.total())
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "found", Label: "Sai lệch tìm thấy", Value: float64(found.total()), Unit: fmt.Sprintf("/ %d", injected), Bad: !good},
		{Key: "moved", Label: "Dòng phải kéo về", Value: float64(moved)},
	}}, nil
}

// ---------- bài 2 ----------

type payment struct {
	at      int // phút mình ghi nhận
	theirAt int // phút bên kia ghi nhận, -1 là không bao giờ
}

func runTiming(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		day   = 24 * 60
		now   = 2 * day // đang là nửa đêm, hết ngày thứ hai
		tz    = 7 * 60  // bên kia dùng giờ UTC, mình dùng giờ Việt Nam
		grace = 30      // phút: lâu hơn hẳn độ trễ bình thường
	)
	rng := rand.New(rand.NewPCG(1, 2))
	n := p["per_hour"] * 48
	pays := make([]payment, n)
	for i := range pays {
		at := i * now / n
		pays[i] = payment{at, at + rng.IntN(p["lag_min"]+1)}
	}
	for i := range p["real"] { // mất thật, rải trong ngày đầu tiên
		pays[(i+1)*(n/4)/(p["real"]+1)].theirAt = -1
	}

	// missing: tới phút t mình có mà bên kia chưa có, xét các giao dịch mình ghi trước phút before.
	missing := func(t, before int) (ids []int) {
		for i, x := range pays {
			if x.at < before && (x.theirAt < 0 || x.theirAt >= t) {
				ids = append(ids, i)
			}
		}
		return ids
	}
	var alarms []int
	delay := 0
	switch variant {
	case "now":
		alarms = missing(now, now)
	case "by-day": // sao kê "ngày 1" của hai bên, mỗi bên cắt theo nửa đêm của mình
		for i, x := range pays {
			ours, theirs := x.at < day, x.theirAt >= tz && x.theirAt < day+tz
			if ours != theirs {
				alarms = append(alarms, i)
			}
		}
	case "cutoff":
		alarms = missing(now, now-grace)
		delay = grace
	case "recheck":
		first := missing(now, now)
		alarms = nil
		for _, i := range first {
			if x := pays[i]; x.theirAt < 0 || x.theirAt >= now+grace {
				alarms = append(alarms, i)
			}
		}
		em.Logf("Lần đầu lệch %d. Chờ %d phút rồi hỏi lại đúng những giao dịch đó: còn %d", len(first), grace, len(alarms))
		delay = grace
	}
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	real := 0
	for _, i := range alarms {
		if pays[i].theirAt < 0 {
			real++
		}
	}
	fake := len(alarms) - real
	em.Logf("%d cảnh báo: %d thật, %d báo nhầm", len(alarms), real, fake)
	good := real == p["real"] && fake == 0
	summary := fmt.Sprintf("Đúng: %d cảnh báo, cái nào cũng là mất thật.", real)
	if !good {
		summary = fmt.Sprintf("Sai: %d cảnh báo thì %d là báo nhầm. Sau một tuần sẽ không ai đọc nữa.", len(alarms), fake)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "real", Label: "Mất thật tìm được", Value: float64(real), Unit: fmt.Sprintf("/ %d", p["real"]), Bad: real != p["real"]},
		{Key: "fake", Label: "Báo nhầm", Value: float64(fake), Bad: fake > 0},
		{Key: "delay", Label: "Báo chậm đi", Value: float64(delay), Unit: "phút"},
	}}, nil
}

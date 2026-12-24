// Package coalescing: chủ đề 52. Một key nóng chiếm hết database, và ba cách để người khác không bị vạ lây.
package coalescing

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	hotRPS := func(def int) lab.Param {
		return lab.Param{Key: "hot_rps", Label: "Request mỗi giây vào chỗ nóng", Default: def, Min: 100, Max: 5000}
	}
	dur := lab.Param{Key: "run_ms", Label: "Chạy trong (ms)", Default: 1500, Min: 1000, Max: 5000}

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "52", ID: "hot-key", Order: 1, Badge: "Cơ bản",
		Title:       "Cả server vào đọc một thông báo",
		Description: "Mọi người cùng mở một kênh. Các kênh khác chẳng liên quan, vì sao cũng chậm theo?",
		Params:      []lab.Param{hotRPS(2000), dur},
		Variants: []lab.Variant{
			{ID: "direct", Label: "Mỗi request một query", Kind: "naive"},
			{ID: "singleflight", Label: "Gộp các request trùng", Kind: "solution"},
			{ID: "short-cache", Label: "Gộp + cache 200 ms", Kind: "solution"},
		},
		Run: runHot,
	}, lessonFS, "lesson/hot-key"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "52", ID: "routing", Order: 2, Badge: "Nhiều server",
		Title:       "Gộp rồi, nhưng có 50 server",
		Description: "singleflight chỉ gộp trong một tiến trình. Load balancer rải request ra 50 tiến trình.",
		Params: []lab.Param{hotRPS(2000), dur,
			{Key: "instances", Label: "Số server", Default: 50, Min: 2, Max: 100}},
		Variants: []lab.Variant{
			{ID: "random", Label: "Load balancer rải ngẫu nhiên", Kind: "naive"},
			{ID: "by-key", Label: "Cùng key thì về cùng server", Kind: "solution"},
		},
		Run: runRouting,
	}, lessonFS, "lesson/routing"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "52", ID: "key-limit", Order: 3, Badge: "Không gộp được",
		Title:       "Cùng kênh nóng, nhưng mỗi người đọc một trang",
		Description: "Câu query không trùng nhau nên không có gì để gộp. Bảo vệ các kênh khác bằng cách nào?",
		Params: []lab.Param{hotRPS(1000), dur,
			{Key: "limit", Label: "Số query cùng lúc cho một kênh", Help: "Chỉ dùng cho bản có giới hạn", Default: 3, Min: 1, Max: 10}},
		Variants: []lab.Variant{
			{ID: "singleflight-only", Label: "Chỉ có singleflight", Kind: "naive"},
			{ID: "per-key-limit", Label: "Giới hạn query đồng thời theo kênh", Kind: "solution"},
		},
		Run: runKeyLimit,
	}, lessonFS, "lesson/key-limit"))
}

const (
	dbSlots  = 10
	dbWork   = 20 * time.Millisecond
	otherRPS = 100
	patience = 300 * time.Millisecond // người dùng chờ tối đa
	slowP99  = 70.0                   // ms, gấp hơn 3 lần lúc bình thường
	hotKey   = "kênh-nóng"
)

// database xử lý tối đa dbSlots query cùng lúc, mỗi query dbWork: trần là 500 query/giây.
type database struct {
	slots   chan struct{}
	queries atomic.Int64
	hot     atomic.Int64
}

func (d *database) query(ctx context.Context, isHot bool) error {
	select {
	case d.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-d.slots }()
	d.queries.Add(1)
	if isHot {
		d.hot.Add(1)
	}
	t := time.NewTimer(dbWork)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// openLoop phát request theo nhịp rps trong dur, không chờ request trước xong, giống người dùng thật.
func openLoop(ctx context.Context, rps int, dur time.Duration, wg *sync.WaitGroup, fn func(i int)) {
	start := time.Now()
	for sent := 0; ctx.Err() == nil; {
		el := time.Since(start)
		if el >= dur {
			return
		}
		for ; sent < int(el.Seconds()*float64(rps)); sent++ {
			i := sent // chụp lại: vòng lặp còn tăng sent trong lúc goroutine chạy
			wg.Go(func() { fn(i) })
		}
		time.Sleep(time.Millisecond)
	}
}

// flight gộp các lời gọi trùng key. Query chạy với ctx riêng, để một người bỏ đi không làm hỏng việc chung.
func flight(ctx context.Context, g *singleflight.Group, key string, fn func(context.Context) error) error {
	ch := g.DoChan(key, func() (any, error) {
		c, cancel := context.WithTimeout(context.WithoutCancel(ctx), patience)
		defer cancel()
		return nil, fn(c)
	})
	select {
	case r := <-ch:
		return r.Err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// drive bắn hai luồng tải vào cùng một database: chỗ nóng (qua hot) và các kênh bình thường (query thẳng).
func drive(ctx context.Context, p map[string]int, em *lab.Emitter, hot func(ctx context.Context, db *database, i int) error) (lab.Result, error) {
	db := &database{slots: make(chan struct{}, dbSlots)}
	dur := time.Duration(p["run_ms"]) * time.Millisecond
	em.Logf("Database chịu được %d query/giây. Chỗ nóng %d request/s, các kênh khác %d request/s",
		int(float64(dbSlots)/dbWork.Seconds()), p["hot_rps"], otherRPS)
	var (
		mu                         sync.Mutex
		lat                        []time.Duration
		otherAll, hotAll, hotServe atomic.Int64
		loops, wg                  sync.WaitGroup
	)
	loops.Go(func() {
		openLoop(ctx, p["hot_rps"], dur, &wg, func(i int) {
			c, cancel := context.WithTimeout(ctx, patience)
			defer cancel()
			hotAll.Add(1)
			if hot(c, db, i) == nil {
				hotServe.Add(1)
			}
		})
	})
	loops.Go(func() {
		openLoop(ctx, otherRPS, dur, &wg, func(int) {
			c, cancel := context.WithTimeout(ctx, patience)
			defer cancel()
			otherAll.Add(1)
			t := time.Now()
			if db.query(c, false) == nil {
				mu.Lock()
				lat = append(lat, time.Since(t))
				mu.Unlock()
			}
		})
	})
	loops.Wait()
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}
	pct := 100 * float64(len(lat)) / float64(max(1, otherAll.Load()))
	p99 := 0.0
	if len(lat) > 0 {
		slices.Sort(lat)
		p99 = float64(lat[int(0.99*float64(len(lat)-1))].Microseconds()) / 1000
	}
	hotPct := 100 * float64(hotServe.Load()) / float64(max(1, hotAll.Load()))
	em.Logf("Chỗ nóng: %d request thành %d query. Các kênh khác: %d/%d thành công", hotAll.Load(), db.hot.Load(), len(lat), otherAll.Load())
	failed, slow := pct < 98, p99 > slowP99
	summary := fmt.Sprintf("Đúng: các kênh khác thành công %.0f%%, p99 %.0f ms.", pct, p99)
	switch {
	case failed:
		summary = fmt.Sprintf("Sai: các kênh khác chỉ thành công %.0f%%, dù không ai đụng tới chúng.", pct)
	case slow:
		summary = fmt.Sprintf("Sai: các kênh khác không lỗi nhưng p99 lên %.0f ms, bình thường là %d ms.", p99, dbWork.Milliseconds())
	}
	return lab.Result{OK: !failed && !slow, Summary: summary, Metrics: []lab.Metric{
		{Key: "other_ok", Label: "Kênh khác thành công", Value: pct, Unit: "%", Bad: failed},
		{Key: "other_p99", Label: "Kênh khác p99", Value: p99, Unit: "ms", Bad: slow},
		{Key: "hot_queries", Label: "Query cho chỗ nóng", Value: float64(db.hot.Load())},
		{Key: "hot_ok", Label: "Request nóng được trả lời", Value: hotPct, Unit: "%"},
	}}, nil
}

// ---------- bài 1 ----------

func runHot(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	var g singleflight.Group
	var fresh atomic.Int64 // cache còn hạn tới thời điểm này (nano giây)
	return drive(ctx, p, em, func(ctx context.Context, db *database, _ int) error {
		load := func(ctx context.Context) error { return db.query(ctx, true) }
		if variant == "direct" {
			return load(ctx)
		}
		if variant == "short-cache" {
			if time.Now().UnixNano() < fresh.Load() {
				return nil
			}
			inner := load
			load = func(ctx context.Context) error {
				err := inner(ctx)
				if err == nil {
					fresh.Store(time.Now().Add(200 * time.Millisecond).UnixNano())
				}
				return err
			}
		}
		return flight(ctx, &g, hotKey, load)
	})
}

// ---------- bài 2 ----------

func runRouting(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	groups := make([]singleflight.Group, p["instances"]) // mỗi server một singleflight riêng
	var used sync.Map
	res, err := drive(ctx, p, em, func(ctx context.Context, db *database, _ int) error {
		at := 7 % len(groups) // hash(kênh) % số server: luôn cùng một chỗ
		if variant == "random" {
			at = rand.IntN(len(groups))
		}
		used.Store(at, true)
		return flight(ctx, &groups[at], hotKey, func(ctx context.Context) error { return db.query(ctx, true) })
	})
	n := 0
	used.Range(func(any, any) bool { n++; return true })
	em.Logf("Kênh nóng được phục vụ bởi %d server", n)
	return res, err
}

// ---------- bài 3 ----------

func runKeyLimit(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	var g singleflight.Group
	limit := make(chan struct{}, p["limit"]) // ngoài đời là một cái cho mỗi kênh
	return drive(ctx, p, em, func(ctx context.Context, db *database, i int) error {
		key := hotKey + "/trang-" + strconv.Itoa(i) // mỗi người đang cuộn tới một chỗ khác
		return flight(ctx, &g, key, func(ctx context.Context) error {
			if variant == "per-key-limit" {
				select {
				case limit <- struct{}{}:
					defer func() { <-limit }()
				default:
					return errBusy // 503 ngay, client tự thử lại sau
				}
			}
			return db.query(ctx, true)
		})
	})
}

var errBusy = errors.New("kênh này đang quá đông")

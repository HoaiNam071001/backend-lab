// Package shedding: chủ đề 54. Quá tải thì phải bỏ bớt việc, và bỏ đúng việc.
package shedding

import (
	"context"
	"embed"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "54", ID: "dead-work", Order: 1, Badge: "Việc của người đã đi",
		Title:       "Server bận rộn phục vụ người đã bỏ đi",
		Description: "Tải gấp đôi sức xử lý. Client chờ quá hạn thì bỏ đi, nhưng request của họ vẫn nằm trong hàng.",
		Params: []lab.Param{
			{Key: "rps", Label: "Request đến mỗi giây", Default: 1000, Min: 50, Max: 5000},
			{Key: "workers", Label: "Số worker", Default: 10, Min: 1, Max: 100},
			{Key: "work_ms", Label: "Mỗi request mất (ms)", Default: 20, Min: 5, Max: 200},
			{Key: "patience_ms", Label: "Client chờ tối đa (ms)", Default: 300, Min: 50, Max: 3000},
			{Key: "run_ms", Label: "Chạy trong (ms)", Default: 2000, Min: 500, Max: 8000},
		},
		Variants: []lab.Variant{
			{ID: "fifo", Label: "Làm lần lượt, không nhìn hạn", Kind: "naive"},
			{ID: "deadline", Label: "Bỏ request không còn kịp hạn", Kind: "solution"},
			{ID: "lifo", Label: "Bỏ request quá hạn + làm cái mới nhất trước", Kind: "solution"},
		},
		Run: runDeadWork,
	}, lessonFS, "lesson/dead-work"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "54", ID: "priority", Order: 2, Badge: "Bỏ cái nào trước",
		Title:       "Thanh toán bị từ chối để nhường chỗ cho log",
		Description: "1/5 số request là thanh toán, còn lại là thống kê gửi ngầm. Quá tải gấp đôi thì phải bỏ một nửa. Bỏ nửa nào?",
		Params: []lab.Param{
			{Key: "rps", Label: "Tổng request mỗi giây", Default: 1000, Min: 50, Max: 5000},
			{Key: "pay_pct", Label: "Phần trăm là thanh toán", Default: 20, Min: 1, Max: 90},
			{Key: "workers", Label: "Số worker", Default: 10, Min: 1, Max: 100},
			{Key: "work_ms", Label: "Mỗi request mất (ms)", Default: 20, Min: 5, Max: 200},
			{Key: "run_ms", Label: "Chạy trong (ms)", Default: 2000, Min: 500, Max: 8000},
		},
		Variants: []lab.Variant{
			{ID: "equal", Label: "Hàng đầy thì từ chối, không phân biệt", Kind: "naive"},
			{ID: "threshold", Label: "Hàng đầy một nửa là thôi nhận thống kê", Kind: "solution"},
			{ID: "two-queues", Label: "Hai hàng riêng, thanh toán đi trước", Kind: "solution"},
		},
		Run: runPriority,
	}, lessonFS, "lesson/priority"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "54", ID: "cascade", Order: 3, Badge: "Sập dây chuyền",
		Title:       "Một máy chết kéo cả cụm chết theo",
		Description: "Cụm 4 máy đang chạy ổn. Một máy chết, tải của nó dồn sang ba máy còn lại.",
		Params: []lab.Param{
			{Key: "nodes", Label: "Số máy", Default: 4, Min: 2, Max: 20},
			{Key: "node_rps", Label: "Mỗi máy xử lý được (request/s)", Default: 300, Min: 50, Max: 5000},
			{Key: "load_pct", Label: "Tải so với sức cả cụm (%)", Default: 85, Min: 10, Max: 150},
			{Key: "memory", Label: "Máy hết RAM khi giữ quá (request)", Default: 200, Min: 50, Max: 5000},
		},
		Variants: []lab.Variant{
			{ID: "accept-all", Label: "Nhận hết", Kind: "naive"},
			{ID: "shed", Label: "Mỗi máy tự giới hạn hàng đợi", Kind: "solution"},
		},
		Run: runCascade,
	}, lessonFS, "lesson/cascade"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// request nằm trong hàng đợi.
type request struct {
	at      time.Time
	payment bool
}

// queue là hàng đợi có khóa, vì các cách trong bài cần bỏ bớt và lấy từ cuối, điều channel không làm được.
type queue struct {
	mu     sync.Mutex
	cond   *sync.Cond
	items  []request
	closed bool
}

func newQueue() *queue {
	q := &queue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *queue) close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.cond.Broadcast()
}

// push thêm request nếu admit đồng ý. admit nhận hàng đợi hiện tại.
func (q *queue) push(r request, admit func(items []request) bool) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if admit != nil && !admit(q.items) {
		return false
	}
	q.items = append(q.items, r)
	q.cond.Signal()
	return true
}

// pop chờ và lấy một request. pick chọn vị trí cần lấy. Trả false khi hàng đã đóng và rỗng.
func (q *queue) pop(pick func(items []request) int) (request, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 {
		if q.closed {
			return request{}, false
		}
		q.cond.Wait()
	}
	i := 0
	if pick != nil {
		i = pick(q.items)
	}
	r := q.items[i]
	q.items = slices.Delete(q.items, i, i+1)
	return r, true
}

// openLoop phát request theo đồng hồ, không chờ request trước xong. Trả số request đã phát.
func openLoop(ctx context.Context, rps int, dur time.Duration, fn func(i int)) int {
	start, sent := time.Now(), 0
	for ctx.Err() == nil {
		el := min(time.Since(start), dur)
		for ; sent < int(el.Seconds()*float64(rps)); sent++ {
			fn(sent)
		}
		if el >= dur {
			break
		}
		time.Sleep(time.Millisecond)
	}
	return sent
}

// ---------- bài 1 ----------

func runDeadWork(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	work, patience := time.Duration(p["work_ms"])*time.Millisecond, time.Duration(p["patience_ms"])*time.Millisecond
	capacity := float64(p["workers"]) * 1000 / float64(p["work_ms"])
	em.Logf("Đến %d/s, xử lý được khoảng %.0f/s, client chờ tối đa %d ms", p["rps"], capacity, p["patience_ms"])

	q := newQueue()
	var pick func([]request) int
	if variant == "lifo" {
		pick = func(items []request) int { return len(items) - 1 }
	}
	var (
		mu                    sync.Mutex
		useful, late, dropped int
		lat                   []time.Duration
		wg                    sync.WaitGroup
	)
	for range p["workers"] {
		wg.Go(func() {
			for {
				r, ok := q.pop(pick)
				if !ok || ctx.Err() != nil {
					return
				}
				// Phải còn đủ thời gian để làm XONG, không phải chỉ còn hạn lúc bắt đầu.
				if variant != "fifo" && time.Since(r.at)+work*3/2 > patience {
					mu.Lock()
					dropped++
					mu.Unlock()
					continue
				}
				time.Sleep(work)
				d := time.Since(r.at)
				mu.Lock()
				if d <= patience {
					useful++
					lat = append(lat, d)
				} else {
					late++
				}
				mu.Unlock()
			}
		})
	}
	total := openLoop(ctx, p["rps"], time.Duration(p["run_ms"])*time.Millisecond, func(int) {
		q.push(request{at: time.Now()}, nil)
	})
	q.close()
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	p50 := 0.0
	if len(lat) > 0 {
		slices.Sort(lat)
		p50 = ms(lat[len(lat)/2])
	}
	em.Logf("%d request: %d kịp, %d làm xong khi khách đã đi, %d bỏ không làm", total, useful, late, dropped)
	wastedPct := 100 * float64(late) / float64(max(1, useful+late))
	bad := wastedPct > 5
	summary := fmt.Sprintf("Đúng: gần như mọi việc đã làm đều có người nhận, %d khách được phục vụ.", useful)
	if bad {
		summary = fmt.Sprintf("Sai: %.0f%% công sức server dành cho khách đã bỏ đi.", wastedPct)
	}
	return lab.Result{OK: !bad && useful > 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "useful", Label: "Khách được phục vụ kịp", Value: float64(useful)},
		{Key: "late", Label: "Làm xong khi khách đã đi", Value: float64(late), Bad: bad},
		{Key: "dropped", Label: "Bỏ, không làm", Value: float64(dropped)},
		{Key: "p50", Label: "p50 của khách được phục vụ", Value: p50, Unit: "ms"},
	}}, nil
}

// ---------- bài 2 ----------

func runPriority(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const size = 60
	work := time.Duration(p["work_ms"]) * time.Millisecond
	em.Logf("Đến %d/s (%d%% thanh toán), xử lý được khoảng %.0f/s, hàng đợi %d chỗ",
		p["rps"], p["pay_pct"], float64(p["workers"])*1000/float64(p["work_ms"]), size)

	q := newQueue()
	countLow := func(items []request) (n int) {
		for _, r := range items {
			if !r.payment {
				n++
			}
		}
		return n
	}
	admit := func(r request) func([]request) bool {
		return func(items []request) bool {
			switch variant {
			case "threshold": // thống kê chỉ được vào khi hàng còn vắng
				return len(items) < size/2 || (r.payment && len(items) < size)
			case "two-queues": // mỗi loại một nửa số chỗ, không lấn của nhau
				low := countLow(items)
				if r.payment {
					return len(items)-low < size/2
				}
				return low < size/2
			default:
				return len(items) < size
			}
		}
	}
	pick := func(items []request) int {
		if variant == "two-queues" {
			return max(0, slices.IndexFunc(items, func(r request) bool { return r.payment }))
		}
		return 0
	}

	var (
		mu       sync.Mutex
		payDone  int
		lowDone  int
		payLat   []time.Duration
		payTotal int
		wg       sync.WaitGroup
	)
	for range p["workers"] {
		wg.Go(func() {
			for {
				r, ok := q.pop(pick)
				if !ok || ctx.Err() != nil {
					return
				}
				time.Sleep(work)
				mu.Lock()
				if r.payment {
					payDone++
					payLat = append(payLat, time.Since(r.at))
				} else {
					lowDone++
				}
				mu.Unlock()
			}
		})
	}
	acc := 0
	total := openLoop(ctx, p["rps"], time.Duration(p["run_ms"])*time.Millisecond, func(int) {
		// Rải đều thanh toán theo đúng tỉ lệ thay vì ngẫu nhiên, để lần chạy nào cũng so được.
		acc += p["pay_pct"]
		r := request{at: time.Now(), payment: acc >= 100}
		if r.payment {
			acc -= 100
			payTotal++
		}
		q.push(r, admit(r))
	})
	q.close()
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	payPct := 100 * float64(payDone) / float64(max(1, payTotal))
	lowPct := 100 * float64(lowDone) / float64(max(1, total-payTotal))
	p99 := 0.0
	if len(payLat) > 0 {
		slices.Sort(payLat)
		p99 = ms(payLat[int(0.99*float64(len(payLat)-1))])
	}
	em.Logf("Thanh toán %d/%d, thống kê %d/%d", payDone, payTotal, lowDone, total-payTotal)
	good := payPct >= 98
	summary := fmt.Sprintf("Đúng: %.0f%% thanh toán được nhận, phần phải bỏ là thống kê.", payPct)
	if !good {
		summary = fmt.Sprintf("Sai: chỉ %.0f%% thanh toán được nhận, trong khi thống kê vẫn chiếm chỗ.", payPct)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "pay", Label: "Thanh toán được phục vụ", Value: payPct, Unit: "%", Bad: !good},
		{Key: "low", Label: "Thống kê được phục vụ", Value: lowPct, Unit: "%"},
		{Key: "total", Label: "Tổng request đã làm", Value: float64(payDone + lowDone)},
		{Key: "p99", Label: "Thanh toán p99", Value: p99, Unit: "ms"},
	}}, nil
}

// ---------- bài 3 ----------

type node struct {
	alive bool
	queue float64
}

// runCascade là mô phỏng theo từng bước 10 ms của thời gian ảo, không chạy tải thật: kết quả luôn giống nhau.
func runCascade(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		step     = 0.01 // giây
		duration = 20.0
		killAt   = 2.0
	)
	n, rate, memory := p["nodes"], float64(p["node_rps"]), float64(p["memory"])
	load := float64(n) * rate * float64(p["load_pct"]) / 100
	limit := memory / 4
	em.Logf("%d máy × %.0f/s, tải %.0f/s: mỗi máy dùng %d%% sức", n, rate, load, p["load_pct"])

	nodes := make([]node, n)
	for i := range nodes {
		nodes[i].alive = true
	}
	alive := n
	offered, served, shed := 0.0, 0.0, 0.0
	for t := 0.0; t < duration; t += step {
		if alive == n && t >= killAt {
			nodes[0] = node{}
			alive--
			if alive > 0 {
				em.Warnf("t = %4.1f s: máy 1 hỏng phần cứng. Mỗi máy còn lại nhận %.0f/s", t, load/float64(alive))
			}
		}
		arriving := load * step
		offered += arriving
		if alive == 0 {
			continue
		}
		share := arriving / float64(alive) // load balancer chia đều cho máy còn sống
		for i := range nodes {
			nd := &nodes[i]
			if !nd.alive {
				continue
			}
			in := share
			if variant == "shed" {
				in = min(share, max(0, limit+rate*step-nd.queue)) // hàng đầy: trả 503 phần dư
				shed += share - in
			}
			nd.queue += in
			done := min(nd.queue, rate*step)
			nd.queue -= done
			served += done
		}
		// Kiểm tra RAM sau khi mọi máy đã nhận phần của mình ở bước này.
		for i := range nodes {
			if nodes[i].alive && nodes[i].queue > memory {
				nodes[i] = node{}
				alive--
				em.Warnf("t = %4.1f s: máy %d hết RAM vì hàng đợi quá dài. Còn %d máy", t, i+1, alive)
			}
		}
	}
	okPct := 100 * served / offered
	good := alive >= n-1
	em.Logf("Hết %.0f giây: còn %d máy, phục vụ %.0f%% request", duration, alive, okPct)
	summary := fmt.Sprintf("Đúng: chỉ mất đúng máy bị hỏng, %.0f%% request vẫn được phục vụ.", okPct)
	if !good {
		summary = fmt.Sprintf("Sai: một máy hỏng kéo theo %d máy khác chết.", n-1-alive)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "alive", Label: "Máy còn sống", Value: float64(alive), Bad: !good},
		{Key: "served", Label: "Request được phục vụ", Value: okPct, Unit: "%"},
		{Key: "shed", Label: "Từ chối chủ động", Value: 100 * shed / offered, Unit: "%"},
	}}, ctx.Err()
}

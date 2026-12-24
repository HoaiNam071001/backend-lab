// Package resilience: chủ đề 21. Dịch vụ phụ thuộc chậm kéo sập dịch vụ chính, và cách cô lập nó.
package resilience

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "21", ID: "slow-dependency", Order: 1, Badge: "Cơ bản",
		Title:       "Gợi ý sản phẩm treo, thanh toán chết theo",
		Description: "Dịch vụ gợi ý (không quan trọng) bị treo. Thanh toán không hề gọi nó. Thanh toán có sống không?",
		Params: []lab.Param{
			{Key: "slots", Label: "Số request server xử lý cùng lúc", Default: 50, Min: 5, Max: 500},
			{Key: "rec_rps", Label: "Request gợi ý mỗi giây", Default: 300, Min: 10, Max: 2000},
			{Key: "timeout_ms", Label: "Timeout khi gọi gợi ý (ms)", Default: 300, Min: 10, Max: 2000},
			{Key: "run_ms", Label: "Chạy trong (ms)", Default: 2000, Min: 1000, Max: 8000},
		},
		Variants: []lab.Variant{
			{ID: "no-timeout", Label: "Không đặt timeout", Kind: "naive"},
			{ID: "timeout", Label: "Chỉ có timeout", Kind: "naive"},
			{ID: "bulkhead", Label: "Timeout + bulkhead", Kind: "solution"},
			{ID: "breaker", Label: "Timeout + circuit breaker", Kind: "solution"},
		},
		Run: runSlowDependency,
	}, lessonFS, "lesson/slow-dependency"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "21", ID: "recovery", Order: 2, Badge: "Lúc hồi phục",
		Title:       "Dịch vụ vừa sống lại đã bị đè chết",
		Description: "Dịch vụ phụ thuộc khởi động lại, cache còn lạnh nên mới chịu được rất ít request. Ai cho nó thời gian gượng dậy?",
		Params: []lab.Param{
			{Key: "rps", Label: "Request mỗi giây", Default: 400, Min: 100, Max: 2000},
			{Key: "down_ms", Label: "Chết trong (ms)", Default: 500, Min: 100, Max: 2000},
			{Key: "cold_limit", Label: "Lúc còn lạnh chịu được (đồng thời)", Default: 3, Min: 1, Max: 50},
			{Key: "run_ms", Label: "Chạy trong (ms)", Default: 3000, Min: 2000, Max: 10000},
		},
		Variants: []lab.Variant{
			{ID: "no-breaker", Label: "Không có breaker", Kind: "naive"},
			{ID: "no-half-open", Label: "Breaker mở xong thì cho vào hết", Kind: "naive"},
			{ID: "half-open", Label: "Breaker có half-open", Kind: "solution"},
		},
		Run: runRecovery,
	}, lessonFS, "lesson/recovery"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// openLoop phát request theo nhịp rps trong dur, không chờ request trước xong, giống người dùng thật.
func openLoop(ctx context.Context, rps int, dur time.Duration, wg *sync.WaitGroup, fn func(at time.Duration)) {
	start := time.Now()
	for sent := 0; ctx.Err() == nil; {
		el := time.Since(start)
		if el >= dur {
			return
		}
		for ; sent < int(el.Seconds()*float64(rps)); sent++ {
			wg.Go(func() { fn(el) })
		}
		time.Sleep(time.Millisecond)
	}
}

// ---------- circuit breaker ----------

var errOpen = errors.New("circuit breaker đang mở")

// breaker: đóng (cho qua) → mở (từ chối ngay) → nửa mở (cho từng request thăm dò) → đóng.
type breaker struct {
	mu        sync.Mutex
	failLimit int           // số lỗi liên tiếp để mở
	openFor   time.Duration // mở bao lâu trước khi thử lại
	probes    int           // số lần thăm dò thành công liên tiếp để đóng lại; 0 = bỏ bước nửa mở
	state     string        // "", "open", "half"
	fails     int
	successes int
	probing   bool
	openedAt  time.Time
	onChange  func(state string)
}

func (b *breaker) set(state string) {
	b.state, b.fails, b.successes, b.probing = state, 0, 0, false
	if state == "open" {
		b.openedAt = time.Now()
	}
	if b.onChange != nil {
		b.onChange(state)
	}
}

func (b *breaker) allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == "open" && time.Since(b.openedAt) >= b.openFor {
		if b.probes > 0 {
			b.set("half")
		} else {
			b.set("")
		}
	}
	switch {
	case b.state == "open", b.state == "half" && b.probing:
		return errOpen
	case b.state == "half":
		b.probing = true // mỗi lúc chỉ một request thăm dò
	}
	return nil
}

func (b *breaker) report(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case "half":
		b.probing = false
		if err != nil {
			b.set("open")
		} else if b.successes++; b.successes >= b.probes {
			b.set("")
		}
	case "":
		if err == nil {
			b.fails = 0
		} else if b.fails++; b.fails >= b.failLimit {
			b.set("open")
		}
	}
}

func (b *breaker) do(fn func() error) error {
	if err := b.allow(); err != nil {
		return err
	}
	err := fn()
	b.report(err)
	return err
}

func stateName(s string) string {
	return map[string]string{"": "đóng", "open": "mở", "half": "nửa mở"}[s]
}

// ---------- bài 1 ----------

func runSlowDependency(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		payRPS   = 100
		payWork  = 20 * time.Millisecond
		patience = 300 * time.Millisecond // khách chờ tối đa để tới lượt
	)
	dur, timeout := time.Duration(p["run_ms"])*time.Millisecond, time.Duration(p["timeout_ms"])*time.Millisecond
	em.Logf("Server xử lý cùng lúc %d request. Gợi ý %d/s (đang treo), thanh toán %d/s", p["slots"], p["rec_rps"], payRPS)

	runCtx, cancel := context.WithCancel(ctx) // để dọn các lời gọi treo khi đo xong
	defer cancel()
	slots := make(chan struct{}, p["slots"])
	enter := func() bool {
		t := time.NewTimer(patience)
		defer t.Stop()
		select {
		case slots <- struct{}{}:
			return true
		case <-t.C:
			return false
		case <-runCtx.Done():
			return false
		}
	}
	recommend := func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() } // treo mãi

	recSlots := make(chan struct{}, max(1, p["slots"]/5)) // bulkhead: gợi ý chỉ được dùng 1/5 server
	br := &breaker{failLimit: 5, openFor: time.Second, probes: 1, onChange: func(s string) { em.Logf("Breaker: %s", stateName(s)) }}
	var recHeld, recPeak, fallback atomic.Int64
	callRec := func() error {
		cctx := runCtx
		if variant != "no-timeout" {
			var c context.CancelFunc
			cctx, c = context.WithTimeout(runCtx, timeout)
			defer c()
		}
		return recommend(cctx)
	}
	recHandler := func(time.Duration) {
		if !enter() {
			return
		}
		defer func() { <-slots }()
		n := recHeld.Add(1)
		defer recHeld.Add(-1)
		for old := recPeak.Load(); n > old && !recPeak.CompareAndSwap(old, n); old = recPeak.Load() {
		}
		var err error
		switch variant {
		case "bulkhead":
			select {
			case recSlots <- struct{}{}:
				err = callRec()
				<-recSlots
			default:
				err = errOpen // hết phần của mình: dùng dữ liệu dự phòng ngay
			}
		case "breaker":
			err = br.do(callRec)
		default:
			err = callRec()
		}
		if err != nil {
			fallback.Add(1) // trang vẫn hiện, chỉ thiếu phần gợi ý
		}
	}

	var (
		mu       sync.Mutex
		lat      []time.Duration
		payTotal int
		payWG    sync.WaitGroup
		recWG    sync.WaitGroup
	)
	pay := func(time.Duration) {
		t0 := time.Now()
		ok := enter()
		if ok {
			_ = sleep(runCtx, payWork)
			<-slots
		}
		mu.Lock()
		defer mu.Unlock()
		payTotal++
		if ok {
			lat = append(lat, time.Since(t0))
		}
	}
	var loops sync.WaitGroup
	loops.Go(func() { openLoop(ctx, p["rec_rps"], dur, &recWG, recHandler) })
	loops.Go(func() { openLoop(ctx, payRPS, dur, &payWG, pay) })
	loops.Wait()
	payWG.Wait()
	cancel()
	recWG.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	okPct := 100 * float64(len(lat)) / float64(max(1, payTotal))
	p99 := 0.0
	if len(lat) > 0 {
		slices.Sort(lat)
		p99 = ms(lat[int(0.99*float64(len(lat)-1))])
	}
	em.Logf("Thanh toán: %d/%d thành công. Gợi ý chiếm tới %d chỗ", len(lat), payTotal, recPeak.Load())
	good := okPct >= 95
	summary := fmt.Sprintf("Đúng: %.0f%% thanh toán thành công dù gợi ý vẫn đang treo.", okPct)
	if !good {
		summary = fmt.Sprintf("Sai: chỉ %.0f%% thanh toán thành công, vì một tính năng phụ bị treo.", okPct)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "pay_ok", Label: "Thanh toán thành công", Value: okPct, Unit: "%", Bad: !good},
		{Key: "pay_p99", Label: "Thanh toán p99", Value: p99, Unit: "ms"},
		{Key: "rec_peak", Label: "Chỗ bị gợi ý chiếm (cao nhất)", Value: float64(recPeak.Load()), Bad: recPeak.Load() >= int64(p["slots"])},
		{Key: "fallback", Label: "Trang hiện không có gợi ý", Value: float64(fallback.Load())},
	}}, nil
}

// ---------- bài 2 ----------

var errDown = errors.New("dịch vụ không sẵn sàng")

// coldService chết tới lúc wakeAt. Sống lại thì còn lạnh: quá limit lời gọi đồng thời là sập tiếp.
// Trả lời thành công đủ warmAfter lần thì nóng máy, từ đó chịu được mọi tải trong thí nghiệm.
type coldService struct {
	mu        sync.Mutex
	limit     int
	inflight  int
	served    int
	wakeAt    time.Time
	crashes   int
	calls     int
	warmAt    time.Time
	onRelapse func()
}

const (
	warmAfter = 10
	restart   = 300 * time.Millisecond
	coldWork  = 20 * time.Millisecond
)

func (s *coldService) call(ctx context.Context) error {
	s.mu.Lock()
	s.calls++
	if time.Now().Before(s.wakeAt) {
		s.mu.Unlock()
		return errDown
	}
	if s.warmAt.IsZero() && s.inflight >= s.limit { // còn lạnh mà bị dồn: sập
		s.crashes++
		s.served = 0
		s.wakeAt = time.Now().Add(restart)
		s.mu.Unlock()
		s.onRelapse()
		return errDown
	}
	s.inflight++
	s.mu.Unlock()

	err := sleep(ctx, coldWork)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.inflight--
	if err != nil {
		return err
	}
	if time.Now().Before(s.wakeAt) {
		return errDown // sập trong lúc đang xử lý
	}
	if s.served++; s.served >= warmAfter && s.warmAt.IsZero() {
		s.warmAt = time.Now()
	}
	return nil
}

func runRecovery(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	dur, down := time.Duration(p["run_ms"])*time.Millisecond, time.Duration(p["down_ms"])*time.Millisecond
	start := time.Now()
	svc := &coldService{limit: p["cold_limit"], wakeAt: start.Add(down)}
	svc.onRelapse = func() { em.Warnf("Dịch vụ vừa dậy, cache còn lạnh, bị dồn nên sập lại") }
	em.Logf("Dịch vụ chết %.0f ms. Lúc mới dậy chỉ chịu %d lời gọi cùng lúc, tải thật cần khoảng %.0f",
		ms(down), p["cold_limit"], float64(p["rps"])*coldWork.Seconds())

	br := &breaker{failLimit: 5, openFor: 200 * time.Millisecond, onChange: func(s string) { em.Logf("Breaker: %s", stateName(s)) }}
	if variant == "half-open" {
		br.probes = warmAfter
	}
	var tailOK, tailAll, realOK atomic.Int64
	var wg sync.WaitGroup
	openLoop(ctx, p["rps"], dur, &wg, func(at time.Duration) {
		var err error
		if variant == "no-breaker" {
			err = svc.call(ctx)
		} else {
			err = br.do(func() error { return svc.call(ctx) })
		}
		if err == nil {
			realOK.Add(1)
		}
		if at >= dur*4/5 { // 1/5 cuối: đáng lẽ đã bình thường từ lâu
			tailAll.Add(1)
			if err == nil {
				tailOK.Add(1)
			}
		}
	})
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return lab.Result{}, err
	}

	pct := 100 * float64(tailOK.Load()) / float64(max(1, tailAll.Load()))
	good := pct >= 95
	recover := 0.0
	if !svc.warmAt.IsZero() {
		recover = ms(svc.warmAt.Sub(start.Add(down)))
	}
	summary := fmt.Sprintf("Đúng: dịch vụ hồi phục hẳn sau %.0f ms kể từ lúc dậy.", recover)
	if !good {
		summary = fmt.Sprintf("Sai: dịch vụ dậy rồi lại sập %d lần, tới cuối vẫn chưa phục vụ được.", svc.crashes)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "tail", Label: "Thành công ở 1/5 cuối", Value: pct, Unit: "%", Bad: !good},
		{Key: "crashes", Label: "Số lần sập lại", Value: float64(svc.crashes), Bad: svc.crashes > 0},
		{Key: "calls", Label: "Lời gọi tới dịch vụ", Value: float64(svc.calls)},
		{Key: "ok", Label: "Lời gọi thành công", Value: float64(realOK.Load())},
	}}, nil
}

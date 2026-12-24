// Package signing: chủ đề 44. Ký request bằng HMAC, chống sửa nội dung và chống gửi lại.
package signing

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "44", ID: "tamper", Order: 1, Badge: "Chống sửa",
		Title:       "Request bị sửa trên đường đi",
		Description: "Kẻ xấu lấy được một request hợp lệ, sửa vài chỗ rồi gửi tiếp. Server có nhận ra không?",
		Variants: []lab.Variant{
			{ID: "api-key", Label: "Chỉ gửi API key", Kind: "naive"},
			{ID: "body-only", Label: "HMAC, chỉ ký body", Kind: "naive"},
			{ID: "full", Label: "HMAC, ký cả method, đường dẫn, query, body", Kind: "solution"},
		},
		Run: runTamper,
	}, lessonFS, "lesson/tamper"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "44", ID: "replay", Order: 2, Badge: "Chống gửi lại",
		Title:       "Gửi lại nguyên xi một request hợp lệ",
		Description: "Không sửa một byte nào, chỉ gửi lại. Chữ ký vẫn đúng. Chuyển tiền mấy lần?",
		Params: []lab.Param{
			{Key: "copies", Label: "Số bản gửi lại ngay lập tức", Default: 20, Min: 1, Max: 1000},
			{Key: "window_s", Label: "Cửa sổ thời gian (giây)", Default: 300, Min: 10, Max: 3600},
		},
		Variants: []lab.Variant{
			{ID: "signature-only", Label: "Chỉ kiểm tra chữ ký", Kind: "naive"},
			{ID: "timestamp", Label: "Thêm timestamp", Kind: "naive"},
			{ID: "nonce", Label: "Timestamp + nonce", Kind: "solution"},
		},
		Run: runReplay,
	}, lessonFS, "lesson/replay"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "44", ID: "webhook", Order: 3, Badge: "Nhận webhook",
		Title:       "Webhook thật mà chữ ký cứ sai",
		Description: "Nhận webhook từ cổng thanh toán. Chữ ký tính ra không khớp dù không ai sửa gì.",
		Variants: []lab.Variant{
			{ID: "reencode", Label: "Parse JSON rồi mã hóa lại để ký", Kind: "naive"},
			{ID: "raw-body", Label: "Ký trên đúng những byte nhận được", Kind: "solution"},
		},
		Run: runWebhook,
	}, lessonFS, "lesson/webhook"))
}

var secret = []byte("bí mật chỉ hai bên biết")

func sign(parts ...string) string {
	m := hmac.New(sha256.New, secret)
	// Mỗi phần có độ dài đứng trước, để "ab"+"c" và "a"+"bc" không cho cùng chữ ký.
	for _, p := range parts {
		_, _ = fmt.Fprintf(m, "%d:%s", len(p), p)
	}
	return hex.EncodeToString(m.Sum(nil))
}

// verify so sánh trong thời gian cố định. Dùng == thì thời gian so sánh lộ dần chữ ký đúng.
func verify(got, want string) bool { return hmac.Equal([]byte(got), []byte(want)) }

// ---------- bài 1 ----------

func signedParts(variant, method, path, query, body string) []string {
	if variant == "body-only" {
		return []string{body}
	}
	return []string{method, path, query, body}
}

func runTamper(ctx context.Context, variant string, _ map[string]int, em *lab.Emitter) (lab.Result, error) {
	srv := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		ok := false
		if variant == "api-key" {
			ok = verify(r.Header.Get("X-Api-Key"), "key-cua-shop")
		} else {
			want := sign(signedParts(variant, r.Method, r.URL.Path, r.URL.RawQuery, string(body))...)
			ok = verify(r.Header.Get("X-Signature"), want)
		}
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})

	type request struct{ name, method, path, query, body string }
	original := request{"bản gốc", "POST", "/transfer", "currency=VND", `{"to":"lan","amount":10}`}
	// Header do client thật tạo ra cho bản gốc. Kẻ xấu chỉ chép lại được, không tự ký được.
	header := http.Header{"X-Api-Key": {"key-cua-shop"}, "X-Signature": {
		sign(signedParts(variant, original.method, original.path, original.query, original.body)...),
	}}
	send := func(q request) bool {
		r := httptest.NewRequestWithContext(ctx, q.method, q.path+"?"+q.query, strings.NewReader(q.body))
		r.Header = header.Clone()
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return w.Code == http.StatusOK
	}

	legit := send(original)
	em.Logf("Bản gốc: nhận = %v", legit)
	attacks := []request{
		{"đổi số tiền", "POST", "/transfer", "currency=VND", `{"to":"lan","amount":10000}`},
		{"đổi người nhận", "POST", "/transfer", "currency=VND", `{"to":"ke-xau","amount":10}`},
		{"đổi đường dẫn", "POST", "/transfer/schedule-daily", "currency=VND", original.body},
		{"đổi query", "POST", "/transfer", "currency=USD", original.body},
		{"đổi method", "DELETE", "/transfer", "currency=VND", original.body},
	}
	passed := 0
	for _, a := range attacks {
		if send(a) {
			passed++
			em.Warnf("LỌT: %s → %s %s?%s %s", a.name, a.method, a.path, a.query, a.body)
		} else {
			em.Logf("chặn được: %s", a.name)
		}
	}
	summary := "Đúng: bản gốc được nhận, mọi bản bị sửa đều bị chặn."
	if passed > 0 {
		summary = fmt.Sprintf("Sai: %d/%d bản bị sửa vẫn được server chấp nhận.", passed, len(attacks))
	} else if !legit {
		summary = "Sai: request thật cũng bị từ chối."
	}
	return lab.Result{OK: legit && passed == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "passed", Label: "Bản bị sửa lọt qua", Value: float64(passed), Bad: passed > 0},
		{Key: "attacks", Label: "Số kiểu sửa đã thử", Value: float64(len(attacks))},
	}}, ctx.Err()
}

// ---------- bài 2 ----------

// nonceStore nhớ các nonce đã dùng cho tới khi hết hạn. Nhiều instance thì thay bằng Redis: SET key 1 NX EX ttl.
type nonceStore struct {
	mu   sync.Mutex
	seen map[string]time.Time // nonce → lúc được quên
}

// use trả true nếu nonce chưa ai dùng. Kiểm tra và ghi phải nằm trong cùng một khóa.
func (s *nonceStore) use(nonce string, now time.Time, ttl time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for n, exp := range s.seen {
		if now.After(exp) {
			delete(s.seen, n)
		}
	}
	if _, used := s.seen[nonce]; used {
		return false
	}
	s.seen[nonce] = now.Add(ttl)
	return true
}

type signedRequest struct {
	body, nonce, signature string
	at                     int64
}

func newSigned(body string, now time.Time) signedRequest {
	r := signedRequest{body: body, nonce: rand.Text(), at: now.Unix()}
	r.signature = sign(r.body, r.nonce, strconv.FormatInt(r.at, 10)) // ký cả nonce và timestamp
	return r
}

var (
	errSignature = errors.New("chữ ký sai")
	errStale     = errors.New("quá cũ hoặc ở tương lai")
	errReplayed  = errors.New("nonce đã dùng")
)

func check(variant string, r signedRequest, now time.Time, window time.Duration, nonces *nonceStore) error {
	if !verify(r.signature, sign(r.body, r.nonce, strconv.FormatInt(r.at, 10))) {
		return errSignature
	}
	if variant == "signature-only" {
		return nil
	}
	if age := now.Sub(time.Unix(r.at, 0)); age > window || age < -window {
		return errStale
	}
	// Nhớ nonce lâu gấp đôi cửa sổ, vì đồng hồ bên gửi có thể chạy nhanh hơn tối đa một cửa sổ.
	if variant == "nonce" && !nonces.use(r.nonce, now, 2*window) {
		return errReplayed
	}
	return nil
}

func runReplay(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	window := time.Duration(p["window_s"]) * time.Second
	nonces := &nonceStore{seen: map[string]time.Time{}}
	now := time.Unix(1_800_000_000, 0) // đồng hồ giả, để "chờ" hết cửa sổ mà không phải chờ thật

	req := newSigned(`{"to":"lan","amount":10}`, now)
	var transfers, legit atomic.Int64
	if check(variant, req, now, window, nonces) == nil {
		transfers.Add(1)
		legit.Add(1)
	}
	em.Logf("Request thật: chuyển %d lần", transfers.Load())

	var wg sync.WaitGroup
	for range p["copies"] {
		wg.Go(func() {
			if check(variant, req, now.Add(2*time.Second), window, nonces) == nil {
				transfers.Add(1)
			}
		})
	}
	wg.Wait()
	quick := transfers.Load() - legit.Load()
	em.Logf("Gửi lại %d bản sau 2 giây: lọt %d", p["copies"], quick)

	late := 0
	if err := check(variant, req, now.Add(window+time.Hour), window, nonces); err == nil {
		late = 1
		em.Warn("Gửi lại sau hơn một giờ: vẫn lọt")
	} else {
		em.Logf("Gửi lại sau hơn một giờ: bị chặn (%v)", err)
	}
	// Request thật tiếp theo, nội dung giống hệt, vẫn phải được nhận.
	second := check(variant, newSigned(req.body, now), now, window, nonces) == nil
	em.Logf("Khách thật chuyển thêm một lần y hệt: nhận = %v", second)

	extra := int(quick) + late
	summary := "Đúng: bản gửi lại nào cũng bị chặn, request thật vẫn qua."
	if extra > 0 {
		summary = fmt.Sprintf("Sai: một lần bấm mà chuyển tiền %d lần.", extra+1)
	}
	return lab.Result{OK: extra == 0 && legit.Load() == 1 && second, Summary: summary, Metrics: []lab.Metric{
		{Key: "quick", Label: "Bản gửi lại ngay bị lọt", Value: float64(quick), Bad: quick > 0},
		{Key: "late", Label: "Bản gửi lại sau 1 giờ bị lọt", Value: float64(late), Bad: late > 0},
		{Key: "nonces", Label: "Nonce phải nhớ", Value: float64(len(nonces.seen))},
	}}, ctx.Err()
}

// ---------- bài 3 ----------

func runWebhook(ctx context.Context, variant string, _ map[string]int, em *lab.Emitter) (lab.Result, error) {
	// Đều là JSON hợp lệ mà một dịch vụ viết bằng ngôn ngữ khác có thể gửi.
	payloads := []struct{ name, body string }{
		{"gọn, đúng thứ tự", `{"amount":10,"id":"ev_1"}`},
		{"có dấu cách", `{"amount": 10, "id": "ev_2"}`},
		{"thứ tự khóa khác", `{"id":"ev_3","amount":10}`},
		{"số viết 10.00", `{"amount":10.00,"id":"ev_4"}`},
		{"có ký tự &", `{"amount":10,"id":"ev_5","note":"trà & bánh"}`},
	}
	rejected := 0
	for _, pl := range payloads {
		signature := sign(pl.body) // cổng thanh toán ký trên đúng chuỗi byte nó gửi
		toSign := pl.body
		if variant == "reencode" {
			var v map[string]any
			if err := json.Unmarshal([]byte(pl.body), &v); err != nil {
				return lab.Result{}, err
			}
			b, err := json.Marshal(v)
			if err != nil {
				return lab.Result{}, err
			}
			toSign = string(b)
		}
		if verify(signature, sign(toSign)) {
			em.Logf("nhận: %s", pl.name)
			continue
		}
		rejected++
		em.Warnf("từ chối oan (%s):\n  nhận được  %s\n  đem đi ký  %s", pl.name, pl.body, toSign)
	}
	forged := verify(sign(payloads[0].body), sign(`{"amount":99,"id":"ev_1"}`))
	summary := "Đúng: mọi webhook thật đều được nhận."
	if rejected > 0 {
		summary = fmt.Sprintf("Sai: %d/%d webhook thật bị từ chối oan.", rejected, len(payloads))
	}
	return lab.Result{OK: rejected == 0 && !forged, Summary: summary, Metrics: []lab.Metric{
		{Key: "rejected", Label: "Webhook thật bị từ chối", Value: float64(rejected), Bad: rejected > 0},
		{Key: "total", Label: "Webhook đã gửi", Value: float64(len(payloads))},
	}}, ctx.Err()
}

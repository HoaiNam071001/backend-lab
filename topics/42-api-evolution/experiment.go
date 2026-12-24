// Package apievolution: chủ đề 42. Đổi API mà không làm hỏng app cũ còn nằm trên máy người dùng.
package apievolution

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "42", ID: "response", Order: 1, Badge: "Đổi câu trả lời",
		Title:       "Đổi tên một trường, app cũ hiện 0 đồng",
		Description: "Server đổi `amount` thành một object có loại tiền. Một phần người dùng chưa cập nhật app.",
		Params: []lab.Param{
			{Key: "clients", Label: "Số người dùng", Default: 200, Min: 10, Max: 2000},
			{Key: "old_pct", Label: "Còn dùng app cũ (%)", Default: 60, Min: 1, Max: 99},
		},
		Variants: []lab.Variant{
			{ID: "rename", Label: "Đổi tên trường", Kind: "naive"},
			{ID: "retype", Label: "Giữ tên, đổi kiểu", Kind: "naive"},
			{ID: "add-field", Label: "Thêm trường mới, giữ trường cũ", Kind: "solution"},
			{ID: "version", Label: "Client khai báo phiên bản", Kind: "solution"},
		},
		Run: runResponse,
	}, lessonFS, "lesson/response"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "42", ID: "round-trip", Order: 2, Badge: "Đọc rồi ghi lại",
		Title:       "App cũ sửa số điện thoại, mất luôn dữ liệu mới",
		Description: "Server có thêm một trường. App cũ không biết nó, đọc hồ sơ về, sửa một chỗ rồi gửi cả hồ sơ lên.",
		Params: []lab.Param{
			{Key: "users", Label: "Số người sửa hồ sơ", Default: 200, Min: 10, Max: 2000},
			{Key: "old_pct", Label: "Còn dùng app cũ (%)", Default: 60, Min: 1, Max: 99},
		},
		Variants: []lab.Variant{
			{ID: "replace", Label: "PUT, thay cả bản ghi", Kind: "naive"},
			{ID: "keep-missing", Label: "Trường không gửi thì giữ nguyên", Kind: "solution"},
			{ID: "patch", Label: "PATCH, chỉ gửi trường đã sửa", Kind: "solution"},
		},
		Run: runRoundTrip,
	}, lessonFS, "lesson/round-trip"))
}

// call gọi HTTP thật tới server thử, trả mã trạng thái và body.
func call(ctx context.Context, c *http.Client, method, url, version string, body []byte) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if version != "" {
		req.Header.Set("API-Version", version)
	}
	resp, err := c.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// ---------- bài 1 ----------

const price = 5_000_000

type amountV2 struct {
	Value    int64  `json:"value"`
	Currency string `json:"currency"`
}

// orderHandler là server SAU khi đổi.
func orderHandler(variant string) http.HandlerFunc {
	v2 := amountV2{price, "VND"}
	return func(w http.ResponseWriter, r *http.Request) {
		switch variant {
		case "rename":
			writeJSON(w, map[string]any{"id": 1, "total": v2})
		case "retype":
			writeJSON(w, map[string]any{"id": 1, "amount": v2})
		case "add-field":
			writeJSON(w, map[string]any{"id": 1, "amount": price, "total": v2})
		case "version":
			if r.Header.Get("API-Version") == "2025-11" {
				writeJSON(w, map[string]any{"id": 1, "total": v2})
				return
			}
			writeJSON(w, map[string]any{"id": 1, "amount": price}) // không khai báo thì là client cũ
		}
	}
}

func runResponse(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	srv := httptest.NewServer(orderHandler(variant))
	defer srv.Close()
	n := p["clients"]
	old := n * p["old_pct"] / 100
	var zero, loud, okOld, okNew int
	for i := range n {
		isOld := i < old
		version := "2025-11"
		if isOld {
			version = "" // app cũ ra đời trước khi có header này
		}
		_, body, err := call(ctx, srv.Client(), http.MethodGet, srv.URL, version, nil)
		if err != nil {
			return lab.Result{}, err
		}
		if i == 0 {
			em.Logf("App cũ nhận: %s", bytes.TrimSpace(body))
		}
		if i == n-1 {
			em.Logf("App mới nhận: %s", bytes.TrimSpace(body))
		}
		var shown int64
		if isOld {
			var o struct {
				Amount int64 `json:"amount"`
			}
			err = json.Unmarshal(body, &o)
			shown = o.Amount
		} else {
			var o struct {
				Total amountV2 `json:"total"`
			}
			if variant == "retype" { // bản này app mới đọc đúng tên cũ
				var x struct {
					Amount amountV2 `json:"amount"`
				}
				err = json.Unmarshal(body, &x)
				o.Total = x.Amount
			} else {
				err = json.Unmarshal(body, &o)
			}
			shown = o.Total.Value
		}
		switch {
		case err != nil:
			loud++
			if loud == 1 {
				em.Warnf("App cũ báo lỗi: %v", err)
			}
		case shown != price:
			zero++
			if zero == 1 {
				em.Warnf("App cũ không báo lỗi gì, chỉ hiện: %s đồng", strconv.FormatInt(shown, 10))
			}
		case isOld:
			okOld++
		default:
			okNew++
		}
	}
	good := okOld+okNew == n
	summary := fmt.Sprintf("Đúng: cả %d người dùng đều thấy đúng 5.000.000 đồng.", n)
	if zero > 0 {
		summary = fmt.Sprintf("Sai: %d người thấy đơn hàng 0 đồng. HTTP 200, không có lỗi nào trong log.", zero)
	} else if loud > 0 {
		summary = fmt.Sprintf("Sai: %d người dùng app cũ không mở được đơn hàng.", loud)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "ok_old", Label: "App cũ hiện đúng", Value: float64(okOld), Bad: okOld < old},
		{Key: "ok_new", Label: "App mới hiện đúng", Value: float64(okNew), Bad: okNew < n-old},
		{Key: "zero", Label: "Hiện sai mà không báo lỗi", Value: float64(zero), Bad: zero > 0},
		{Key: "loud", Label: "App báo lỗi", Value: float64(loud), Bad: loud > 0},
	}}, nil
}

// ---------- bài 2 ----------

// profile là hồ sơ ở server hiện tại. EmergencyPhone là trường mới, app cũ không biết.
type profile struct {
	Name           string `json:"name"`
	Phone          string `json:"phone"`
	EmergencyPhone string `json:"emergency_phone"`
}

type oldProfile struct { // hồ sơ trong mắt app cũ
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type profileStore struct {
	mu   sync.Mutex
	data map[string]profile
	keep bool // true: trường không có trong request thì giữ nguyên
}

func (s *profileStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.URL.Path
	if r.Method == http.MethodGet {
		writeJSON(w, s.data[id])
		return
	}
	var next profile
	if s.keep || r.Method == http.MethodPatch {
		next = s.data[id] // giải mã đè lên bản đang có: trường vắng mặt không bị đụng tới
	}
	if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.data[id] = next
	writeJSON(w, next)
}

func runRoundTrip(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n := p["users"]
	old := n * p["old_pct"] / 100
	store := &profileStore{data: map[string]profile{}, keep: variant == "keep-missing"}
	for i := range n {
		store.data["/users/"+strconv.Itoa(i)] = profile{"An", "0900000000", "0911111111"}
	}
	srv := httptest.NewServer(store)
	defer srv.Close()

	edit := func(i int) error {
		url := fmt.Sprintf("%s/users/%d", srv.URL, i)
		if variant == "patch" {
			_, _, err := call(ctx, srv.Client(), http.MethodPatch, url, "", []byte(`{"phone":"0999999999"}`))
			return err
		}
		_, body, err := call(ctx, srv.Client(), http.MethodGet, url, "", nil)
		if err != nil {
			return err
		}
		var send []byte
		if i < old {
			var o oldProfile // emergency_phone rơi mất ở đây: struct của app cũ không có chỗ chứa
			if err := json.Unmarshal(body, &o); err != nil {
				return err
			}
			o.Phone = "0999999999"
			send, err = json.Marshal(o)
		} else {
			var o profile
			if err := json.Unmarshal(body, &o); err != nil {
				return err
			}
			o.Phone = "0999999999"
			send, err = json.Marshal(o)
		}
		if err != nil {
			return err
		}
		if i == 0 {
			em.Logf("App cũ nhận về: %s", bytes.TrimSpace(body))
			em.Logf("App cũ gửi lên: %s", send)
		}
		_, _, err = call(ctx, srv.Client(), http.MethodPut, url, "", send)
		return err
	}
	for i := range n {
		if err := edit(i); err != nil {
			return lab.Result{}, err
		}
	}

	lost, updated := 0, 0
	for _, u := range store.data {
		if u.EmergencyPhone == "" {
			lost++
		}
		if u.Phone == "0999999999" {
			updated++
		}
	}
	em.Logf("Sau khi sửa, hồ sơ đầu tiên ở server: %+v", store.data["/users/0"])
	good := lost == 0 && updated == n
	summary := fmt.Sprintf("Đúng: %d người đổi được số, không ai mất dữ liệu.", updated)
	if !good {
		summary = fmt.Sprintf("Sai: %d người mất số liên lạc khẩn cấp dù chỉ sửa số điện thoại.", lost)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "updated", Label: "Sửa số thành công", Value: float64(updated), Bad: updated < n},
		{Key: "lost", Label: "Mất trường mới", Value: float64(lost), Bad: lost > 0},
	}}, nil
}

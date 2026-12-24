// Package revocation: chủ đề 45. Token tự chứa thông tin thì nhanh, nhưng muốn hủy thì làm sao.
package revocation

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "45", ID: "revoke", Order: 1, Badge: "Thu hồi",
		Title:       "Bấm đăng xuất rồi mà token vẫn dùng được",
		Description: "Token bị lộ, chủ tài khoản bấm \"đăng xuất mọi nơi\" ở phút thứ 61. Kẻ trộm còn vào được bao lâu? (Mô phỏng 5 giờ)",
		Params: []lab.Param{
			{Key: "users", Label: "Số người dùng", Default: 500, Min: 50, Max: 3000},
			{Key: "short_min", Label: "Token ngắn hạn sống (phút)", Help: "Chỉ dùng cho bản ngắn hạn", Default: 5, Min: 1, Max: 15},
		},
		Variants: []lab.Variant{
			{ID: "stateless", Label: "Token sống 24 giờ, không hỏi ai", Kind: "naive"},
			{ID: "session", Label: "Mỗi request hỏi kho phiên", Kind: "solution"},
			{ID: "denylist", Label: "Mỗi request xem danh sách đã hủy", Kind: "solution"},
			{ID: "short", Label: "Token ngắn hạn + refresh token", Kind: "solution"},
		},
		Run: runRevoke,
	}, lessonFS, "lesson/revoke"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "45", ID: "refresh", Order: 2, Badge: "Refresh token bị trộm",
		Title:       "Kẻ trộm cứ làm mới mãi",
		Description: "Refresh token sống 30 ngày. Bị chép trộm ngày đầu tiên, chủ tài khoản không hề biết. (Mô phỏng 30 ngày)",
		Params: []lab.Param{
			{Key: "every_h", Label: "Chủ tài khoản mở app mỗi (giờ)", Default: 8, Min: 1, Max: 24},
		},
		Variants: []lab.Variant{
			{ID: "reusable", Label: "Refresh token dùng lại được", Kind: "naive"},
			{ID: "rotate", Label: "Dùng một lần rồi đổi", Kind: "naive"},
			{ID: "detect", Label: "Đổi, và thấy dùng lại thì hủy cả nhóm", Kind: "solution"},
		},
		Run: runRefresh,
	}, lessonFS, "lesson/refresh"))
}

// ---------- token ----------

// claims là nội dung token. Ai cũng đọc được, nhưng không sửa được vì có chữ ký.
type claims struct {
	User int `json:"sub"`
	Exp  int `json:"exp"` // phút
}

var (
	secret     = []byte("khoa-chi-de-hoc")
	errBad     = errors.New("chữ ký sai")
	errExpired = errors.New("token hết hạn")
)

func sign(body string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func issue(c claims) string {
	raw, _ := json.Marshal(c) // struct chỉ có int, không thể lỗi
	body := base64.RawURLEncoding.EncodeToString(raw)
	return body + "." + sign(body)
}

// verify chỉ cần khóa bí mật, không hỏi database. Vì vậy nó nhanh, và cũng vì vậy nó không biết token đã bị hủy.
func verify(token string, now int) (claims, error) {
	body, mac, _ := strings.Cut(token, ".")
	if !hmac.Equal([]byte(mac), []byte(sign(body))) {
		return claims{}, errBad
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return claims{}, err
	}
	var c claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return claims{}, err
	}
	if now >= c.Exp {
		return claims{}, errExpired
	}
	return c, nil
}

// ---------- bài 1 ----------

func runRevoke(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const (
		minutes   = 5 * 60
		revokedAt = 61
		stolen    = 7 // token của người này bị lộ
	)
	life := 24 * 60
	if variant == "short" {
		life = p["short_min"]
	}
	users := p["users"]
	tokens := make([]string, users)
	for u := range tokens {
		tokens[u] = issue(claims{User: u, Exp: life})
	}
	loggedOut := map[int]bool{} // kho phiên, danh sách hủy, hay kho refresh token: đều trả lời câu "người này còn được vào không"
	lookups, requests, lastOK := 0, 0, 0
	for now := range minutes {
		if ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		if now == revokedAt {
			loggedOut[stolen] = true
		}
		for u := range users {
			requests++
			_, err := verify(tokens[u], now)
			if errors.Is(err, errExpired) && variant == "short" {
				lookups++ // chỉ lúc làm mới mới phải hỏi kho
				if !loggedOut[u] {
					tokens[u] = issue(claims{User: u, Exp: now + life})
					err = nil
				}
			}
			if err == nil && (variant == "session" || variant == "denylist") {
				lookups++
				if loggedOut[u] {
					err = errExpired
				}
			}
			if err == nil && u == stolen {
				lastOK = now
			}
		}
	}
	after := max(0, lastOK-revokedAt+1)
	per100 := 100 * float64(lookups) / float64(requests)
	kept := map[string]int{"session": users, "denylist": 1, "short": users}[variant]
	em.Logf("%d request, %d lần hỏi kho chung", requests, lookups)
	em.Logf("Sau khi thu hồi, kẻ trộm còn dùng được %d phút", after)
	good := after <= 15
	summary := fmt.Sprintf("Đúng: kẻ trộm bị chặn sau %d phút, cứ 100 request thì %.0f lần phải hỏi kho.", after, per100)
	if !good {
		summary = fmt.Sprintf("Sai: đã đăng xuất mà %d phút sau token vẫn dùng được.", after)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "after", Label: "Kẻ trộm còn vào được", Value: float64(after), Unit: "phút", Bad: !good},
		{Key: "lookups", Label: "Hỏi kho, mỗi 100 request", Value: per100, Unit: "lần"},
		{Key: "kept", Label: "Số mục phải nhớ", Value: float64(kept)},
	}}, nil
}

// ---------- bài 2 ----------

// server giữ refresh token. Các token đổi từ một lần đăng nhập thuộc cùng một nhóm (family).
type server struct {
	variant string
	next    int
	family  map[int]int  // token → nhóm
	used    map[int]bool // token đã đổi rồi
	dead    map[int]bool // nhóm đã bị hủy
	alarms  int
}

func (s *server) mint(family int) int { s.next++; s.family[s.next] = family; return s.next }

// login tạo nhóm mới.
func (s *server) login() int { s.next++; return s.mint(s.next) }

func (s *server) refresh(token int) (newToken int, ok bool) {
	f := s.family[token]
	if s.dead[f] {
		return 0, false
	}
	if s.variant == "reusable" {
		return token, true
	}
	if s.used[token] {
		if s.variant == "detect" { // token đã đổi mà còn có người đưa ra: có hai bản đang lưu hành
			s.dead[f] = true
			s.alarms++
		}
		return 0, false
	}
	s.used[token] = true
	return s.mint(f), true
}

func runRefresh(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const hours = 30 * 24
	s := &server{variant: variant, family: map[int]int{}, used: map[int]bool{}, dead: map[int]bool{}}
	owner := s.login()
	thief := owner // chép trộm lúc giờ 0
	thiefIn, thiefHours, logins := true, 0, 0
	for h := 1; h <= hours; h++ {
		if thiefIn { // kẻ trộm làm mới mỗi giờ để giữ quyền
			t, ok := s.refresh(thief)
			if thiefIn = ok; ok {
				thief = t
				thiefHours = h
			} else {
				em.Logf("Giờ thứ %d: kẻ trộm bị đá ra", h)
			}
		}
		if h%p["every_h"] == 0 {
			t, ok := s.refresh(owner)
			if !ok {
				logins++
				if logins == 1 {
					em.Warnf("Giờ thứ %d: chủ tài khoản bị bắt đăng nhập lại", h)
				}
				t = s.login()
			}
			owner = t
		}
	}
	good := thiefHours <= 48
	summary := fmt.Sprintf("Đúng: kẻ trộm bị đá ra sau %d giờ, không cần ai báo.", thiefHours)
	if !good {
		summary = fmt.Sprintf("Sai: kẻ trộm ở trong tài khoản suốt %d ngày.", thiefHours/24)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "thief", Label: "Kẻ trộm giữ được quyền", Value: float64(thiefHours), Unit: "giờ", Bad: !good},
		{Key: "logins", Label: "Chủ phải đăng nhập lại", Value: float64(logins), Unit: "lần"},
		{Key: "alarms", Label: "Lần phát hiện bất thường", Value: float64(s.alarms)},
	}}, nil
}

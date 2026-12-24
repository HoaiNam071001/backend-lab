package signing

import (
	"errors"
	"testing"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestTamper(t *testing.T)  { labtest.CheckAll(t, "44", "tamper", nil) }
func TestReplay(t *testing.T)  { labtest.CheckAll(t, "44", "replay", nil) }
func TestWebhook(t *testing.T) { labtest.CheckAll(t, "44", "webhook", nil) }

// Ghép chuỗi không có độ dài thì hai request khác nhau có thể cho cùng chữ ký.
func TestSignSeparatesParts(t *testing.T) {
	if sign("/pay", "1", "00") == sign("/pay", "10", "0") {
		t.Fatal("hai bộ phần khác nhau cho cùng chữ ký")
	}
}

// Không ký timestamp thì kẻ xấu chỉ việc sửa giờ là request cũ thành mới.
func TestTimestampIsSigned(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	r := newSigned("x", now)
	r.at += 3600
	if err := check("nonce", r, now.Add(time.Hour), time.Minute, &nonceStore{seen: map[string]time.Time{}}); !errors.Is(err, errSignature) {
		t.Fatalf("sửa timestamp phải làm sai chữ ký, được: %v", err)
	}
}

func TestNonceForgottenAfterTTL(t *testing.T) {
	s := &nonceStore{seen: map[string]time.Time{}}
	now := time.Unix(0, 0)
	s.use("a", now, time.Minute)
	s.use("b", now.Add(time.Hour), time.Minute)
	if len(s.seen) != 1 {
		t.Fatalf("còn nhớ %d nonce, muốn 1", len(s.seen))
	}
}

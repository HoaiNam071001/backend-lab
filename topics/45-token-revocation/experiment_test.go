package revocation

import (
	"strings"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestRevoke(t *testing.T)  { labtest.CheckAll(t, "45", "revoke", nil) }
func TestRefresh(t *testing.T) { labtest.CheckAll(t, "45", "refresh", nil) }

func TestTokenCannotBeForged(t *testing.T) {
	good := issue(claims{User: 1, Exp: 10})
	if _, err := verify(good, 5); err != nil {
		t.Fatal(err)
	}
	if _, err := verify(good, 10); err == nil {
		t.Error("token hết hạn vẫn được nhận")
	}
	other := issue(claims{User: 2, Exp: 10})
	body, _, _ := strings.Cut(other, ".")
	_, mac, _ := strings.Cut(good, ".")
	if _, err := verify(body+"."+mac, 5); err == nil {
		t.Error("đổi nội dung mà giữ chữ ký cũ vẫn được nhận")
	}
}

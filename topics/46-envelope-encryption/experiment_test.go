package envelope

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestRotate(t *testing.T) {
	labtest.CheckAll(t, "46", "rotate", labtest.Params{"docs": 200, "doc_kb": 16})
}
func TestSwap(t *testing.T)  { labtest.CheckAll(t, "46", "swap", nil) }
func TestNonce(t *testing.T) { labtest.CheckAll(t, "46", "nonce", nil) }

// Sửa một bit bất kỳ thì phải mở không được, kể cả khi sửa AAD.
func TestSealDetectsChange(t *testing.T) {
	key := newKey()
	box := seal(key, []byte("5000000"), []byte("dòng 1"))
	for i := range box {
		bad := append([]byte(nil), box...)
		bad[i] ^= 1
		if _, err := open(key, bad, []byte("dòng 1")); err == nil {
			t.Fatalf("sửa byte %d mà vẫn mở được", i)
		}
	}
	if _, err := open(key, box, []byte("dòng 2")); err == nil {
		t.Fatal("AAD khác mà vẫn mở được")
	}
}

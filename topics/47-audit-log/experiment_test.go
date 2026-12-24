package auditlog

import (
	"bytes"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestTamper(t *testing.T)     { labtest.CheckAll(t, "47", "tamper", labtest.Params{"events": 200}) }
func TestConcurrent(t *testing.T) { labtest.CheckAll(t, "47", "concurrent", nil) }

// Các trường phải tách bạch: dời chữ từ trường này sang trường kia thì hash phải khác.
func TestDigestSeparatesFields(t *testing.T) {
	if bytes.Equal(digest(nil, event{actor: "ab", action: "c"}), digest(nil, event{actor: "a", action: "bc"})) {
		t.Fatal("hai dòng khác nhau cho cùng hash")
	}
}

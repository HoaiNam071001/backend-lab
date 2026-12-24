package apievolution

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestResponse(t *testing.T)  { labtest.CheckAll(t, "42", "response", nil) }
func TestRoundTrip(t *testing.T) { labtest.CheckAll(t, "42", "round-trip", nil) }

// Đổi tên trường là lỗi im lặng, đổi kiểu là lỗi ầm ĩ. Bài học dựa vào khác biệt này.
func TestRenameIsSilentRetypeIsLoud(t *testing.T) {
	rename, retype := labtest.Run(t, "42", "response", "rename", nil), labtest.Run(t, "42", "response", "retype", nil)
	if labtest.Metric(t, rename, "loud") != 0 || labtest.Metric(t, rename, "zero") == 0 {
		t.Error("rename phải hiện sai mà không báo lỗi")
	}
	if labtest.Metric(t, retype, "zero") != 0 || labtest.Metric(t, retype, "loud") == 0 {
		t.Error("retype phải báo lỗi")
	}
}

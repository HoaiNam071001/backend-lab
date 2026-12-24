//go:build !race

package memorymodel

import (
	"runtime"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

// Bản plain cố ý có data race nên chỉ chạy khi không bật -race. Lỗi xuất hiện hay không còn tùy CPU và
// số nhân, đúng như bài học nói: test xanh không chứng minh được gì. Vì vậy máy một nhân thì bỏ qua.
func TestPlainBreaks(t *testing.T) {
	if runtime.GOMAXPROCS(0) < 2 {
		t.Skip("cần ít nhất 2 nhân CPU")
	}
	for _, exp := range []string{"reorder", "torn"} {
		t.Run(exp, func(t *testing.T) {
			for range 5 {
				if !labtest.Run(t, "18", exp, "plain", nil).OK {
					return
				}
			}
			t.Error("5 lần chạy đều không thấy lỗi")
		})
	}
}

//go:build !race

package pprofiling

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

// Các test ở đây đo CPU. Race detector làm từng loại lệnh chậm đi khác nhau nên tỉ lệ không còn đúng,
// và bản thân nó cũng chiếm chỗ trong profile:
// chỉ chạy khi `go test` không có -race.
func TestCPU(t *testing.T) { labtest.CheckAll(t, "35", "cpu", nil) }

// Profile phải chỉ đúng thủ phạm, không thì cả bài học vô nghĩa.
func TestProfilePointsAtCompile(t *testing.T) {
	r := labtest.Run(t, "35", "cpu", "original", nil)
	if c, s := labtest.Metric(t, r, "compile"), labtest.Metric(t, r, "sprintf"); c < 10 || c < 2*s {
		t.Fatalf("regexp.Compile %.1f%%, Sprintf %.1f%%", c, s)
	}
}

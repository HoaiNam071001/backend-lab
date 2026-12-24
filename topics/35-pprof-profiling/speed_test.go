//go:build !race

package pprofiling

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

// Bài này so tốc độ CPU. Race detector làm từng loại lệnh chậm đi khác nhau nên tỉ lệ không còn đúng:
// chỉ chạy khi `go test` không có -race.
func TestCPU(t *testing.T) { labtest.CheckAll(t, "35", "cpu", nil) }

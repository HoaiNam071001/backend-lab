//go:build !race

package racecondition

import "testing"

// Bản naive cố ý có data race nên race detector sẽ báo lỗi: chỉ chạy khi không bật -race.
// Số lần mất cập nhật không xác định, nên chỉ kiểm tra kết quả không vượt quá mong đợi.
func TestNaiveLosesUpdates(t *testing.T) {
	res := runVariant(t, "naive")
	var expected, actual float64
	for _, m := range res.Metrics {
		switch m.Key {
		case "expected":
			expected = m.Value
		case "actual":
			actual = m.Value
		}
	}
	if actual > expected {
		t.Fatalf("thực tế %v lớn hơn mong đợi %v", actual, expected)
	}
	t.Logf("naive: %v/%v, OK=%v", actual, expected, res.OK)
}

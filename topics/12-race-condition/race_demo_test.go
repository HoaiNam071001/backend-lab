//go:build race

package racecondition

import (
	"os"
	"testing"
)

// Xem race detector bắt bản naive. Mặc định bỏ qua để `make race` và CI vẫn xanh:
//
//	RACE_DEMO=1 go test -race -run RaceDetector ./topics/12-race-condition/
func TestRaceDetectorCatchesNaive(t *testing.T) {
	if os.Getenv("RACE_DEMO") == "" {
		t.Skip("đặt RACE_DEMO=1 để chạy (test này cố ý FAIL)")
	}
	runVariant(t, "naive")
}

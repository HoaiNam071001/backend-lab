//go:build race

package memorymodel

import (
	"os"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

// Xem race detector bắt bản plain. Mặc định bỏ qua để `make race` và CI vẫn xanh:
//
//	RACE_DEMO=1 go test -race -run RaceDetector ./topics/18-go-memory-model/
func TestRaceDetectorCatchesPlain(t *testing.T) {
	if os.Getenv("RACE_DEMO") == "" {
		t.Skip("đặt RACE_DEMO=1 để chạy (test này cố ý FAIL)")
	}
	labtest.Run(t, "18", "torn", "plain", small)
}

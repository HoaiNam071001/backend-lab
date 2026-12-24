package hotrow

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestLikeCounter(t *testing.T) {
	labtest.CheckAll(t, "08", "like-counter", labtest.Params{"likes": 100, "hold_ms": 15})
}

func TestLockLate(t *testing.T) {
	labtest.CheckAll(t, "08", "lock-late", labtest.Params{"orders": 60, "step_ms": 8})
}

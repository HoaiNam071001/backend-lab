package poolexhaustion

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestHoldDuringIO(t *testing.T) {
	labtest.CheckAll(t, "01", "hold-during-io", labtest.Params{"requests": 40, "pool": 4, "io_ms": 100, "timeout_ms": 600})
}

func TestNestedAcquire(t *testing.T) {
	labtest.CheckAll(t, "01", "nested-acquire", labtest.Params{"requests": 8, "pool": 4, "timeout_ms": 800})
}

func TestIdleConns(t *testing.T) {
	labtest.CheckAll(t, "01", "idle-conns", labtest.Params{"max_open": 8, "bursts": 5})
}

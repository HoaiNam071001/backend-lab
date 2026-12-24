package idempotency

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestDoubleCharge(t *testing.T) {
	labtest.CheckAll(t, "19", "double-charge", labtest.Params{"work_ms": 100})
}
func TestKeyReuse(t *testing.T) { labtest.CheckAll(t, "19", "key-reuse", nil) }
func TestCrash(t *testing.T)    { labtest.CheckAll(t, "19", "crash", nil) }

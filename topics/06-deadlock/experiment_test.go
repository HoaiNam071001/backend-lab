package deadlock

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestTransfer(t *testing.T) {
	labtest.CheckAll(t, "06", "transfer", labtest.Params{"rounds": 1, "hold_ms": 50})
}

func TestBulkUpsert(t *testing.T) {
	labtest.CheckAll(t, "06", "bulk-upsert", labtest.Params{"workers": 4, "keys": 200})
}

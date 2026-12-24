package migration

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestLockQueue(t *testing.T) {
	labtest.CheckAll(t, "10", "lock-queue", labtest.Params{"report_ms": 1200})
}

func TestCreateIndex(t *testing.T) {
	labtest.CheckAll(t, "10", "create-index", labtest.Params{"rows": 300_000})
}

func TestChangeType(t *testing.T) {
	labtest.CheckAll(t, "10", "change-type", labtest.Params{"rows": 200_000, "batch": 2000})
}

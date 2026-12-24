package partitioning

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestArchive(t *testing.T) {
	labtest.CheckAll(t, "11", "archive", labtest.Params{"rows": 120_000})
}

func TestPruning(t *testing.T) {
	labtest.CheckAll(t, "11", "pruning", labtest.Params{"rows": 60_000})
}

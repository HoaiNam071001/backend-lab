package mvcc

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestBloat(t *testing.T) {
	labtest.CheckAll(t, "07", "bloat", labtest.Params{"rows": 2000, "rounds": 10})
}

func TestLongTx(t *testing.T) {
	labtest.CheckAll(t, "07", "long-tx", labtest.Params{"rows": 1000, "rounds": 25})
}

package multitenancy

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestLeak(t *testing.T) { labtest.CheckAll(t, "39", "leak", nil) }
func TestPool(t *testing.T) { labtest.CheckAll(t, "39", "pool", labtest.Params{"requests": 100}) }
func TestIndex(t *testing.T) {
	labtest.CheckAll(t, "39", "index", labtest.Params{"rows": 100000})
}

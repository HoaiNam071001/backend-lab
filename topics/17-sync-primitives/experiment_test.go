package syncprimitives

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestSingleflight(t *testing.T) {
	labtest.CheckAll(t, "17", "singleflight", labtest.Params{"callers": 50, "query_ms": 300})
}

func TestErrgroup(t *testing.T) { labtest.CheckAll(t, "17", "errgroup", nil) }

func TestPool(t *testing.T) { labtest.CheckAll(t, "17", "pool", labtest.Params{"requests": 2000}) }

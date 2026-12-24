package xidwrap

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestCircle(t *testing.T) { labtest.CheckAll(t, "48", "circle", nil) }
func TestAge(t *testing.T)    { labtest.CheckAll(t, "48", "age", labtest.Params{"burn": 20000}) }
func TestBurnRate(t *testing.T) {
	labtest.CheckAll(t, "48", "burn-rate", labtest.Params{"rows": 1000, "batch": 500})
}

func TestOlderOnCircle(t *testing.T) {
	for _, c := range []struct {
		a, b xid
		want bool
	}{{1, 2, true}, {2, 1, false}, {65535, 0, true}, {0, 32767, true}, {0, 32769, false}} {
		if got := older(c.a, c.b); got != c.want {
			t.Errorf("older(%d, %d) = %v, muốn %v", c.a, c.b, got, c.want)
		}
	}
}

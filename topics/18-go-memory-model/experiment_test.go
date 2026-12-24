package memorymodel

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

// Các cách đúng phải đúng cả khi bật -race.
func TestSolutions(t *testing.T) {
	for _, c := range []struct{ exp, variant string }{
		{"reorder", "atomic"}, {"reorder", "mutex"}, {"torn", "rwmutex"}, {"torn", "pointer"},
	} {
		t.Run(c.exp+"/"+c.variant, func(t *testing.T) {
			if res := labtest.Run(t, "18", c.exp, c.variant, small); !res.OK {
				t.Error(res.Summary)
			}
		})
	}
}

var small = labtest.Params{"rounds": 200_000, "run_ms": 100}

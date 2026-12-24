package twophase

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestAtomic(t *testing.T) { labtest.CheckAll(t, "26", "atomic", nil) }
func TestInDoubt(t *testing.T) {
	labtest.CheckAll(t, "26", "in-doubt", labtest.Params{"down_ms": 600})
}

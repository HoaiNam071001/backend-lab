package tracing

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestPropagate(t *testing.T) { labtest.CheckAll(t, "43", "propagate", nil) }
func TestSampling(t *testing.T)  { labtest.CheckAll(t, "43", "sampling", nil) }

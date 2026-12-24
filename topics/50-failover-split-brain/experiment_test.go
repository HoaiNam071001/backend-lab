package failover

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestSplit(t *testing.T)  { labtest.CheckAll(t, "50", "split", nil) }
func TestDetect(t *testing.T) { labtest.CheckAll(t, "50", "detect", nil) }

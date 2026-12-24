package stampede

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestHotKey(t *testing.T)  { labtest.CheckAll(t, "31", "hot-key", nil) }
func TestSameTtl(t *testing.T) { labtest.CheckAll(t, "31", "same-ttl", nil) }

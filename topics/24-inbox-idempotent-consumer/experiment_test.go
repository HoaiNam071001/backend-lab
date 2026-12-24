package inbox

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestDuplicate(t *testing.T) { labtest.CheckAll(t, "24", "duplicate", nil) }
func TestPoison(t *testing.T)    { labtest.CheckAll(t, "24", "poison", nil) }

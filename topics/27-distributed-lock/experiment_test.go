package distlock

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestExpire(t *testing.T) { labtest.CheckAll(t, "27", "expire", nil) }
func TestUnlock(t *testing.T) { labtest.CheckAll(t, "27", "unlock", nil) }

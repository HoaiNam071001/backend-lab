package invalidation

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestRace(t *testing.T) { labtest.CheckAll(t, "32", "race", nil) }
func TestLost(t *testing.T) { labtest.CheckAll(t, "32", "lost", nil) }

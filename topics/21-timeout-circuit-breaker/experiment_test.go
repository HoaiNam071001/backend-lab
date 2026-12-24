package resilience

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestSlowDependency(t *testing.T) { labtest.CheckAll(t, "21", "slow-dependency", nil) }

func TestRecovery(t *testing.T) { labtest.CheckAll(t, "21", "recovery", nil) }

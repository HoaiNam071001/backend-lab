package loadtest

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestOmission(t *testing.T) { labtest.CheckAll(t, "34", "omission", nil) }
func TestCapacity(t *testing.T) { labtest.CheckAll(t, "34", "capacity", nil) }

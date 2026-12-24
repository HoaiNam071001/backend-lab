package generation

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestOverwrite(t *testing.T) { labtest.CheckAll(t, "53", "overwrite", nil) }
func TestCleanup(t *testing.T)   { labtest.CheckAll(t, "53", "cleanup", nil) }

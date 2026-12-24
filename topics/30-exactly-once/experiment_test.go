package exactlyonce

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestCrash(t *testing.T)       { labtest.CheckAll(t, "30", "crash", nil) }
func TestTransaction(t *testing.T) { labtest.CheckAll(t, "30", "transaction", nil) }

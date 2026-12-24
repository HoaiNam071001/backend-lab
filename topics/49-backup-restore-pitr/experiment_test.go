package pitr

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestDropTable(t *testing.T) { labtest.CheckAll(t, "49", "drop-table", nil) }
func TestVerify(t *testing.T)    { labtest.CheckAll(t, "49", "verify", nil) }

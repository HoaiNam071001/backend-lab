package outbox

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestPublish(t *testing.T) { labtest.CheckAll(t, "23", "publish", nil) }
func TestRelay(t *testing.T)   { labtest.CheckAll(t, "23", "relay", nil) }

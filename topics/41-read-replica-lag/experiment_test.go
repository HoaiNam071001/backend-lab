package replicalag

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestOwnWrite(t *testing.T)  { labtest.CheckAll(t, "41", "own-write", nil) }
func TestBackwards(t *testing.T) { labtest.CheckAll(t, "41", "backwards", nil) }

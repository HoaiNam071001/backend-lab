package eventsourcing

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestAppend(t *testing.T)     { labtest.CheckAll(t, "38", "append", nil) }
func TestProjection(t *testing.T) { labtest.CheckAll(t, "38", "projection", nil) }
func TestOldEvents(t *testing.T)  { labtest.CheckAll(t, "38", "old-events", nil) }

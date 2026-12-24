package coalescing

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestHotKey(t *testing.T)   { labtest.CheckAll(t, "52", "hot-key", nil) }
func TestRouting(t *testing.T)  { labtest.CheckAll(t, "52", "routing", nil) }
func TestKeyLimit(t *testing.T) { labtest.CheckAll(t, "52", "key-limit", nil) }

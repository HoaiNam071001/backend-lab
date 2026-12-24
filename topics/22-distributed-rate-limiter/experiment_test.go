package ratelimiter

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestCount(t *testing.T)  { labtest.CheckAll(t, "22", "count", nil) }
func TestWindow(t *testing.T) { labtest.CheckAll(t, "22", "window", nil) }

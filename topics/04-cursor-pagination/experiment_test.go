package cursorpagination

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestDeepPage(t *testing.T) {
	labtest.CheckAll(t, "04", "deep-page", labtest.Params{"rows": 50000, "depth": 90})
}

func TestShifting(t *testing.T) {
	labtest.CheckAll(t, "04", "shifting", labtest.Params{"rows": 100, "page": 10, "inserts": 3})
}

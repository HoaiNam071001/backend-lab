package locking

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestStock(t *testing.T) {
	labtest.CheckAll(t, "13", "stock", labtest.Params{"workers": 8, "orders": 5, "products": 1, "think_ms": 2})
}

func TestEditForm(t *testing.T) {
	labtest.CheckAll(t, "13", "edit-form", labtest.Params{"think_ms": 400})
}

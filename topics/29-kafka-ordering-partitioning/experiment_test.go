package kafkaorder

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestOrder(t *testing.T) { labtest.CheckAll(t, "29", "order", nil) }
func TestLag(t *testing.T)   { labtest.CheckAll(t, "29", "lag", nil) }

package shedding

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestDeadWork(t *testing.T) { labtest.CheckAll(t, "54", "dead-work", nil) }
func TestPriority(t *testing.T) { labtest.CheckAll(t, "54", "priority", nil) }
func TestCascade(t *testing.T)  { labtest.CheckAll(t, "54", "cascade", nil) }

// Còn đủ sức dự phòng cho một máy hỏng thì nhận hết cũng không sao.
func TestCascadeNeedsHeadroom(t *testing.T) {
	if res := labtest.Run(t, "54", "cascade", "accept-all", labtest.Params{"load_pct": 70}); !res.OK {
		t.Error(res.Summary)
	}
}

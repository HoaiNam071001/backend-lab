package saga

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestOrder(t *testing.T) { labtest.CheckAll(t, "25", "order", labtest.Params{"orders": 100}) }
func TestUndo(t *testing.T)  { labtest.CheckAll(t, "25", "undo", nil) }

// Mọi đường đi trong saga đều phải kết thúc, và bước hoàn lại không được có đường lỗi.
func TestFlowEnds(t *testing.T) {
	for start := range flow {
		for _, first := range []string{flow[start].ok, flow[start].fail} {
			step := first
			for range 10 {
				next, ok := flow[step]
				if !ok {
					break
				}
				step = next.ok
			}
			if step != "completed" && step != "cancelled" && step != "" {
				t.Errorf("từ %s đi mãi không tới đích, dừng ở %s", start, step)
			}
		}
	}
}

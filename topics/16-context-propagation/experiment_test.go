package contextprop

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestClientDisconnect(t *testing.T) {
	labtest.CheckAll(t, "16", "client-disconnect", labtest.Params{"requests": 10, "steps": 4, "step_ms": 60})
}

func TestTimeoutBudget(t *testing.T) {
	labtest.CheckAll(t, "16", "timeout-budget", labtest.Params{"deadline_ms": 300, "price_ms": 1000})
}

// Một dịch vụ treo không được ăn hết thời gian của dịch vụ gọi sau nó.
func TestBudgetLeavesTimeForLaterCalls(t *testing.T) {
	p := labtest.Params{"deadline_ms": 300, "price_ms": 1000}
	shared := labtest.Metric(t, labtest.Run(t, "16", "timeout-budget", "shared", p), "ok_calls")
	budget := labtest.Metric(t, labtest.Run(t, "16", "timeout-budget", "budget", p), "ok_calls")
	if shared != 1 || budget != 2 {
		t.Errorf("số lời gọi thành công: shared = %v (muốn 1), budget = %v (muốn 2)", shared, budget)
	}
}

func TestAfterResponse(t *testing.T) {
	labtest.CheckAll(t, "16", "after-response", labtest.Params{"requests": 10, "write_ms": 30})
}

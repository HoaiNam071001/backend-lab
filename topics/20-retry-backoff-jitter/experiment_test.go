package retry

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestStorm(t *testing.T) { labtest.CheckAll(t, "20", "storm", nil) }

func TestAmplify(t *testing.T) {
	labtest.CheckAll(t, "20", "amplify", nil)
	if got := labtest.Metric(t, labtest.Run(t, "20", "amplify", "every-layer", nil), "per_request"); got != 27 {
		t.Errorf("3 tầng × 3 lần phải thành 27 lời gọi, được %v", got)
	}
}

// Khi DB chỉ chập chờn, budget vẫn đủ để che gần hết lỗi.
func TestBudgetStillHelpsWithSmallErrors(t *testing.T) {
	res := labtest.Run(t, "20", "amplify", "budget", labtest.Params{"fail_pct": 5})
	if got := labtest.Metric(t, res, "errors"); got > 10 {
		t.Errorf("còn %v/1000 lỗi, muốn tối đa 10", got)
	}
}

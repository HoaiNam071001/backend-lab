package workerpool

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestBounded(t *testing.T) {
	labtest.CheckAll(t, "14", "bounded", labtest.Params{"tasks": 300, "limit": 10, "work_ms": 5})
}

func TestOverload(t *testing.T) {
	labtest.CheckAll(t, "14", "overload", labtest.Params{
		"rps": 1000, "workers": 5, "work_ms": 20, "duration_ms": 1000, "queue": 20, "deadline_ms": 400,
	})
}

// Từ chối sớm không làm giảm số request được phục vụ: worker vẫn bận hết công suất.
func TestRejectKeepsThroughput(t *testing.T) {
	p := labtest.Params{"rps": 1000, "workers": 5, "work_ms": 20, "duration_ms": 1000, "queue": 20, "deadline_ms": 400}
	naive := labtest.Metric(t, labtest.Run(t, "14", "overload", "unbounded", p), "in_time")
	reject := labtest.Metric(t, labtest.Run(t, "14", "overload", "reject", p), "in_time")
	if reject <= naive {
		t.Errorf("từ chối sớm phục vụ kịp hạn %v request, không hơn bản naive %v", reject, naive)
	}
}

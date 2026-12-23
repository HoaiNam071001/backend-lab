package skiplocked

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestClaim(t *testing.T) {
	labtest.CheckAll(t, "09", "claim", labtest.Params{"workers": 6, "jobs": 30, "work_ms": 10})
}

func TestCrash(t *testing.T) {
	labtest.CheckAll(t, "09", "crash", labtest.Params{"jobs": 10, "crash_every": 5, "lease_ms": 200})
}

func TestCron(t *testing.T) {
	labtest.CheckAll(t, "09", "cron", labtest.Params{"instances": 3, "job_ms": 50, "skew_ms": 150})
}

// Khi các instance chạy đúng cùng lúc thì riêng advisory lock là đủ. Lệch giờ mới lộ ra điểm yếu.
func TestAdvisoryLockOnlyBlocksConcurrentRuns(t *testing.T) {
	r := labtest.Run(t, "09", "cron", "advisory", labtest.Params{"instances": 3, "job_ms": 500, "skew_ms": 0})
	if !r.OK {
		t.Errorf("các instance chạy cùng lúc mà vẫn gửi trùng: %s", r.Summary)
	}
}

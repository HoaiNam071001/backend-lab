package nplusone

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestNPlusOne(t *testing.T) {
	labtest.CheckAll(t, "03", "n-plus-one", labtest.Params{"orders": 30, "items": 3, "rtt_ms": 0})
}

// Dấu hiệu nhận ra N+1: tăng số dòng thì số query tăng theo. Bản đúng thì đứng yên.
func TestQueryCountGrowsOnlyForLoop(t *testing.T) {
	for _, v := range []string{"loop", "any", "join"} {
		few := labtest.Metric(t, labtest.Run(t, "03", "n-plus-one", v, labtest.Params{"orders": 5, "rtt_ms": 0}), "queries")
		many := labtest.Metric(t, labtest.Run(t, "03", "n-plus-one", v, labtest.Params{"orders": 50, "rtt_ms": 0}), "queries")
		if grew := many > few; grew != (v == "loop") {
			t.Errorf("%s: 5 đơn %v query, 50 đơn %v query", v, few, many)
		}
	}
}

func TestJoinExplosion(t *testing.T) {
	labtest.CheckAll(t, "03", "join-explosion", labtest.Params{"orders": 10})
}

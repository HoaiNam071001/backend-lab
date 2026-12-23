package explainindex

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

var small = labtest.Params{"rows": 100000}

func TestComposite(t *testing.T) { labtest.CheckAll(t, "02", "composite", small) }
func TestPartial(t *testing.T)   { labtest.CheckAll(t, "02", "partial", small) }
func TestSeqScan(t *testing.T) {
	labtest.CheckAll(t, "02", "seq-scan", small)

	// Covering index chỉ có ích nếu planner thật sự dùng nó, tức là đọc ít trang hơn hẳn cả bảng.
	r := labtest.Run(t, "02", "seq-scan", "covering", small)
	if pages, table := labtest.Metric(t, r, "pages"), labtest.Metric(t, r, "table"); pages > table/2 {
		t.Errorf("covering đọc %v trang, bảng %v trang: planner không dùng index", pages, table)
	}
}

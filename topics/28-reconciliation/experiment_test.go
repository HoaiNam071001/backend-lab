package reconciliation

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestDetect(t *testing.T) {
	labtest.CheckAll(t, "28", "detect", labtest.Params{"rows": 20000})
}
func TestDetectOddErrors(t *testing.T) { // số sai lệch lẻ thì tổng vẫn phải khớp, để bản naive vẫn bị lừa
	labtest.CheckAll(t, "28", "detect", labtest.Params{"rows": 20000, "errors": 5})
}
func TestTiming(t *testing.T) { labtest.CheckAll(t, "28", "timing", nil) }

func TestCompare(t *testing.T) {
	var d diffs
	compare(map[int]int64{1: 10, 2: 20, 3: 30}, map[int]int64{1: 10, 2: 25, 4: 40}, &d)
	if (d != diffs{onlyOurs: 1, onlyTheirs: 1, amount: 1}) {
		t.Fatalf("được %+v", d)
	}
}

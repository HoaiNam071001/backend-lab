package penetration

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestMissing(t *testing.T) { labtest.CheckAll(t, "33", "missing", nil) }
func TestTuning(t *testing.T)  { labtest.CheckAll(t, "33", "tuning", nil) }

// Bloom filter được phép nói nhầm "có thể có", nhưng không bao giờ được bỏ sót thứ đã thêm.
func TestBloomNeverForgets(t *testing.T) {
	b := fill(5000, 4)
	for id := uint64(1); id <= 5000; id++ {
		if !b.MayContain(id) {
			t.Fatalf("bỏ sót %d", id)
		}
	}
}

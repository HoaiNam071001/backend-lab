package sharding

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestAddNode(t *testing.T)  { labtest.CheckAll(t, "40", "add-node", nil) }
func TestShardKey(t *testing.T) { labtest.CheckAll(t, "40", "shard-key", nil) }

// Tính chất quan trọng nhất: thêm máy thì key chỉ dời tới máy mới, không bao giờ dời giữa các máy cũ.
func TestKeysOnlyMoveToNewNode(t *testing.T) {
	for _, v := range []string{"ring", "ring-one", "rendezvous"} {
		if n := labtest.Metric(t, labtest.Run(t, "40", "add-node", v, nil), "between"); n != 0 {
			t.Errorf("%s: %v key dời giữa các máy cũ", v, n)
		}
	}
}

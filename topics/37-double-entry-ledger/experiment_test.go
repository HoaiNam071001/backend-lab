package ledger

import (
	"context"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labdb"
	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestDoubleEntry(t *testing.T) { labtest.CheckAll(t, "37", "double-entry", nil) }
func TestSnapshot(t *testing.T) {
	labtest.CheckAll(t, "37", "snapshot", labtest.Params{"entries": 100000})
}

// Sổ cái không cho sửa và không cho xóa.
func TestAppendOnly(t *testing.T) {
	defer labdb.Exclusive(t)()
	ctx := context.Background()
	pool, cleanup, err := labdb.Sandbox(ctx, "37", 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if _, err := pool.Exec(ctx, ledgerSchema); err != nil {
		t.Fatal(err)
	}
	if err := post(ctx, pool, "thử", []leg{{bank, -5}, {1, 5}}, false); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{`UPDATE entries SET amount = 9`, `DELETE FROM entries`} {
		if _, err := pool.Exec(ctx, sql); err == nil {
			t.Errorf("%s phải bị từ chối", sql)
		}
	}
}

package isolationlevels

import (
	"context"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

func run(t *testing.T, exp, variant string, retries int) lab.Result {
	t.Helper()
	defer labdb.Exclusive(t)() // chờ lượt; bỏ qua test nếu chưa có Postgres
	e, ok := lab.Get("05", exp)
	if !ok {
		t.Fatalf("experiment %s chưa đăng ký", exp)
	}
	p := e.ResolveParams(func(k string) (int, bool) {
		switch k {
		case "rounds":
			return 5, true
		case "retries":
			return retries, true
		}
		return 0, false
	})
	res, err := e.Run(context.Background(), variant, p, lab.NewEmitter(func(lab.Event) {}))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestLostUpdate(t *testing.T) {
	cases := []struct {
		variant string
		retries int
		wantOK  bool
	}{
		{"read_committed", 1, false},
		{"repeatable_read", 1, true},
		{"serializable", 1, true},
		{"rc_for_update", 0, true},
		{"rc_atomic_sql", 0, true},
	}
	for _, c := range cases {
		t.Run(c.variant, func(t *testing.T) {
			if res := run(t, "lost-update", c.variant, c.retries); res.OK != c.wantOK {
				t.Fatalf("OK = %v, muốn %v: %s", res.OK, c.wantOK, res.Summary)
			}
		})
	}
}

func TestWriteSkew(t *testing.T) {
	cases := []struct {
		variant string
		retries int
		wantOK  bool
	}{
		{"read_committed", 1, false},
		{"repeatable_read", 1, false},
		{"serializable", 1, true},
		{"rc_for_update", 0, true},
	}
	for _, c := range cases {
		t.Run(c.variant, func(t *testing.T) {
			if res := run(t, "write-skew", c.variant, c.retries); res.OK != c.wantOK {
				t.Fatalf("OK = %v, muốn %v: %s", res.OK, c.wantOK, res.Summary)
			}
		})
	}
}

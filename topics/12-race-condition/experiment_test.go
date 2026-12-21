package racecondition

import (
	"context"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

func runVariant(t *testing.T, variant string) lab.Result {
	t.Helper()
	e, ok := lab.Get("12", "shared-counter")
	if !ok {
		t.Fatal("experiment chưa đăng ký")
	}
	params := e.ResolveParams(func(k string) (int, bool) {
		switch k {
		case "goroutines":
			return 50, true
		case "increments":
			return 500, true
		}
		return 0, false
	})
	em := lab.NewEmitter(func(lab.Event) {})
	res, err := e.Run(context.Background(), variant, params, em)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// Các cách đúng phải luôn đúng, kể cả khi chạy với -race.
func TestSolutionsAreCorrect(t *testing.T) {
	for _, v := range []string{"mutex", "atomic", "cas", "channel"} {
		t.Run(v, func(t *testing.T) {
			if res := runVariant(t, v); !res.OK {
				t.Fatalf("%s sai: %s", v, res.Summary)
			}
		})
	}
}

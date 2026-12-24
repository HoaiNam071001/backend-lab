package configrollout

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestBadFile(t *testing.T) { labtest.CheckAll(t, "51", "bad-file", nil) }
func TestCanary(t *testing.T)  { labtest.CheckAll(t, "51", "canary", nil) }

func TestValidate(t *testing.T) {
	for rules, ok := range map[int]bool{0: false, 1: true, maxRules: true, maxRules + 1: false} {
		if err := validate(config{rules: rules}); (err == nil) != ok {
			t.Errorf("%d luật: lỗi = %v, muốn hợp lệ = %v", rules, err, ok)
		}
	}
}

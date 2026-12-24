package observability

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestBlind(t *testing.T)   { labtest.CheckAll(t, "55", "blind", nil) }
func TestSilence(t *testing.T) { labtest.CheckAll(t, "55", "silence", nil) }

// Mọi thứ khỏe thì không được gọi ai dậy.
func TestNoFalseAlarm(t *testing.T) {
	ok := fault{"khỏe", func(int) *sample { return &sample{0.2} }, -1}
	for _, v := range []string{"threshold", "absent", "dead-man"} {
		if at := detect(ok, v, 1); at >= 0 {
			t.Errorf("%s: báo nhầm ở phút %d", v, at)
		}
	}
}

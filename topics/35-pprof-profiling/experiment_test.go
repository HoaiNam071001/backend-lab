package pprofiling

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestMutex(t *testing.T) { labtest.CheckAll(t, "35", "mutex", nil) }

// Profile phải chỉ đúng thủ phạm, không thì cả bài học vô nghĩa.
func TestProfilePointsAtCompile(t *testing.T) {
	r := labtest.Run(t, "35", "cpu", "original", nil)
	if c, s := labtest.Metric(t, r, "compile"), labtest.Metric(t, r, "sprintf"); c < 10 || c < 2*s {
		t.Fatalf("regexp.Compile %.1f%%, Sprintf %.1f%%", c, s)
	}
}

func TestMaskSameResult(t *testing.T) {
	if a, b := maskCompileEachTime(logLine), maskShared(logLine); a != b || a == logLine {
		t.Fatalf("hai cách che cho kết quả khác nhau: %q và %q", a, b)
	}
}

// go test -run '^$' -bench Mask -cpuprofile cpu.out ./topics/35-pprof-profiling/
func BenchmarkMaskCompileEachTime(b *testing.B) {
	for b.Loop() {
		maskCompileEachTime(logLine)
	}
}

func BenchmarkMaskShared(b *testing.B) {
	for b.Loop() {
		maskShared(logLine)
	}
}

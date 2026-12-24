package gcalloc

import (
	"context"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/labtest"
)

func TestConcat(t *testing.T) { labtest.CheckAll(t, "36", "concat", labtest.Params{"rows": 3000}) }
func TestEscape(t *testing.T) { labtest.CheckAll(t, "36", "escape", labtest.Params{"calls": 100000}) }
func TestLiveHeap(t *testing.T) {
	labtest.CheckAll(t, "36", "live-heap", labtest.Params{"items": 200000})
}

func TestBuildersAgree(t *testing.T) {
	want := buildPlus(context.Background(), 1234)
	for _, grow := range []int{0, 100000} {
		if got := buildBuilder(1234, grow); got != want {
			t.Fatalf("Grow(%d) cho nội dung khác", grow)
		}
	}
}

// go test -bench . -benchmem ./topics/36-gc-allocation/
func BenchmarkPlus(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		buildPlus(b.Context(), 1000)
	}
}

func BenchmarkBuilder(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		buildBuilder(1000, 0)
	}
}

func BenchmarkPrealloc(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		buildBuilder(1000, 1000*(len(csvTail)+4))
	}
}

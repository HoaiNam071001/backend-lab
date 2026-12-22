package racecondition

import (
	"context"
	"fmt"
	"testing"
)

// Đo giá của từng cách sửa. Tắt widen vì runtime.Gosched sẽ che mất chi phí đồng bộ.
//
//	go test -run '^$' -bench . -benchmem -count 5 ./topics/12-race-condition/
func BenchmarkCounter(b *testing.B) {
	const increments = 1000
	for _, g := range []int{1, 8, 100, 1000} {
		for _, v := range []string{"mutex", "atomic", "cas", "channel"} {
			b.Run(fmt.Sprintf("g=%d/%s", g, v), func(b *testing.B) {
				for b.Loop() {
					if _, _, err := count(context.Background(), v, g, increments, false); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*g*increments), "ns/inc")
			})
		}
	}
}

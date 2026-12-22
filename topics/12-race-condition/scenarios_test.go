package racecondition

import (
	"context"
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

// Các cách sửa ở phần mở rộng phải luôn đạt, kể cả khi chạy với -race. Tham số nhỏ cho test nhanh.
func TestScenarioSolutions(t *testing.T) {
	cases := map[string]map[string]int{
		"two-vars":      {"writers": 4, "transfers": 2000},
		"lock-io":       {"requests": 50, "io_ms": 5},
		"read-heavy":    {"readers": 4, "reads": 5000},
		"cas-expensive": {"goroutines": 4, "updates": 50, "work_us": 5},
	}
	for id, p := range cases {
		e, ok := lab.Get("12", id)
		if !ok {
			t.Fatalf("chưa đăng ký %s", id)
		}
		if e.Lesson == nil || e.Lesson.Problem == "" {
			t.Errorf("%s: thiếu lesson/%s/problem.md", id, id)
		}
		params := e.ResolveParams(func(k string) (int, bool) { v, ok := p[k]; return v, ok })
		for _, v := range e.Variants {
			if v.Explain == "" {
				t.Errorf("%s/%s: thiếu file giải thích", id, v.ID)
			}
			if v.Kind != "solution" {
				continue
			}
			t.Run(id+"/"+v.ID, func(t *testing.T) {
				res, err := e.Run(context.Background(), v.ID, params, lab.NewEmitter(func(lab.Event) {}))
				if err != nil {
					t.Fatal(err)
				}
				if !res.OK {
					t.Fatalf("không đạt: %s", res.Summary)
				}
			})
		}
	}
}

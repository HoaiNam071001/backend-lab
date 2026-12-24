// Package labtest là helper test dùng chung cho các chủ đề: chạy một variant và kiểm tra bài học đủ phần.
package labtest

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labdb"
)

// Params là tham số ghi đè cho test, thường nhỏ hơn mặc định để chạy nhanh.
type Params map[string]int

// Run chạy một variant rồi trả kết quả. Bỏ qua test nếu thiếu dịch vụ mà experiment cần.
func Run(t *testing.T, topic, exp, variant string, p Params) lab.Result {
	t.Helper()
	e, ok := lab.Get(topic, exp)
	if !ok {
		t.Fatalf("experiment %s/%s chưa đăng ký", topic, exp)
	}
	if !e.HasVariant(variant) {
		t.Fatalf("%s/%s không có variant %q", topic, exp, variant)
	}
	if slices.Contains(e.Needs, "postgres") {
		defer labdb.Exclusive(t)() // chờ lượt trước khi tính giờ
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for _, need := range e.Needs {
		if err := lab.Probe(ctx, need); err != nil {
			t.Skipf("bỏ qua, thiếu %s: %v", need, err)
		}
	}
	params := e.ResolveParams(func(k string) (int, bool) { v, ok := p[k]; return v, ok })
	res, err := e.Run(ctx, variant, params, lab.NewEmitter(func(ev lab.Event) {
		if ev.Msg != "" {
			t.Logf("%8.1f ms  %s", ev.AtMs, ev.Msg)
		}
	}))
	if err != nil {
		t.Fatalf("%s/%s/%s: %v", topic, exp, variant, err)
	}
	t.Logf("OK=%v %s", res.OK, res.Summary)
	for _, m := range res.Metrics {
		t.Logf("   %-32s %12.1f %s", m.Label, m.Value, m.Unit)
	}
	return res
}

// CheckAll chạy mọi variant: naive phải vi phạm bất biến, solution phải giữ được.
func CheckAll(t *testing.T, topic, exp string, p Params) {
	t.Helper()
	e, ok := lab.Get(topic, exp)
	if !ok {
		t.Fatalf("experiment %s/%s chưa đăng ký", topic, exp)
	}
	for _, v := range e.Variants {
		t.Run(exp+"/"+v.ID, func(t *testing.T) {
			res := Run(t, topic, exp, v.ID, p)
			if want := v.Kind == "solution"; res.OK != want {
				t.Errorf("OK = %v, muốn %v: %s", res.OK, want, res.Summary)
			}
		})
	}
}

// Metric lấy một số liệu theo key.
func Metric(t *testing.T, r lab.Result, key string) float64 {
	t.Helper()
	for _, m := range r.Metrics {
		if m.Key == key {
			return m.Value
		}
	}
	t.Fatalf("không có số liệu %q", key)
	return 0
}

var (
	timelineRe = regexp.MustCompile("(?s)```timeline\\s*\\n(.*?)\\n```")
	kinds      = map[string]bool{"": true, "read": true, "write": true, "lock": true, "unlock": true, "wait": true,
		"fail": true, "ok": true, "retry": true, "send": true, "info": true}
)

// LessonGaps liệt kê những chỗ bài học còn thiếu hoặc hỏng. Rỗng nghĩa là bài đã soạn đủ.
func LessonGaps(e *lab.Experiment) []string {
	if e.Lesson == nil {
		return []string{e.ID + ": chưa có bài học"}
	}
	var gaps []string
	check := func(name, text string) {
		if text == "" {
			gaps = append(gaps, e.ID+": thiếu "+name)
		}
		for _, m := range timelineRe.FindAllStringSubmatch(text, -1) {
			if msg := badTimeline(m[1]); msg != "" {
				gaps = append(gaps, e.ID+"/"+name+": timeline "+msg)
			}
		}
	}
	check("problem", e.Lesson.Problem)
	check("invariant", e.Lesson.Invariant)
	check("compare", e.Lesson.Compare)
	check("takeaways", e.Lesson.Takeaways)
	for _, v := range e.Variants {
		check(v.ID, v.Explain)
	}
	return gaps
}

// badTimeline kiểm tra khối timeline đúng dạng mà web/src/Timeline.tsx đọc được.
func badTimeline(src string) string {
	var spec struct {
		Lanes []string `json:"lanes"`
		Steps []struct {
			Lane int    `json:"lane"`
			Kind string `json:"kind"`
			Text string `json:"text"`
		} `json:"steps"`
	}
	if err := json.Unmarshal([]byte(src), &spec); err != nil {
		return "sai JSON: " + err.Error()
	}
	if len(spec.Lanes) == 0 || len(spec.Steps) == 0 {
		return "thiếu lanes hoặc steps"
	}
	for _, s := range spec.Steps {
		if s.Lane < 0 || s.Lane >= len(spec.Lanes) || !kinds[s.Kind] || s.Text == "" {
			return "có nhịp sai: " + s.Text
		}
	}
	return ""
}

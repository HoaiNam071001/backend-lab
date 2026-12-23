package main

import (
	"testing"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	"github.com/HoaiNam071001/backend-lab/internal/labtest"
	"github.com/HoaiNam071001/backend-lab/internal/topics"
)

// Dấu <!-- prepared: yes --> trong README phải khớp với bài học thật có trong code.
func TestPreparedMarksMatchLessons(t *testing.T) {
	list, err := topics.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, tp := range list {
		exps := lab.ByTopic(tp.ID)
		var gaps []string
		for _, e := range exps {
			gaps = append(gaps, labtest.LessonGaps(e)...)
		}
		complete := len(exps) > 0 && len(gaps) == 0
		if tp.Prepared && !complete {
			t.Errorf("chủ đề %s đánh dấu đã soạn nhưng còn thiếu: %v", tp.ID, gaps)
		}
		if !tp.Prepared && complete {
			t.Errorf("chủ đề %s đã đủ bài học, thêm <!-- prepared: yes --> vào README", tp.ID)
		}
	}
}

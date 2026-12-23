// Package topics đọc danh sách chủ đề từ docs/topics.txt và trạng thái từ README của từng chủ đề.
package topics

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Topic struct {
	ID, Slug, Group, Level, Title, Goal string
	Tags                                []string // thứ cần để chạy bài, xem Tags bên dưới
	Status                              string   // todo | doing | done: tiến độ học của bạn
	Prepared                            bool     // đã soạn sẵn bài học và thí nghiệm, không liên quan tới Status
}

// TagInfo mô tả một tag. Docker = cần chạy bằng Docker (make up...).
type TagInfo struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Docker bool   `json:"docker"`
	Help   string `json:"help"`
}

// Tags là danh sách tag hợp lệ, theo thứ tự hiển thị.
var Tags = []TagInfo{
	{"go", "Go", false, "Chỉ cần Go, không cần Docker"},
	{"postgres", "Postgres", true, "Cần Postgres: make up"},
	{"redis", "Redis", true, "Cần Redis: make up"},
	{"kafka", "Kafka", true, "Cần Kafka: make up-kafka"},
	{"toxiproxy", "Toxiproxy", true, "Giả lập mạng lỗi: make up-chaos"},
	{"jaeger", "Jaeger", true, "Xem trace: make up-obs"},
	{"pprof", "pprof", false, "Profiling có sẵn trong Go"},
	{"k6", "k6", false, "Load test, cài bằng brew install k6"},
}

// NeedsDocker cho biết chủ đề có cần dịch vụ chạy bằng Docker không.
func (t Topic) NeedsDocker() bool {
	for _, tag := range t.Tags {
		for _, info := range Tags {
			if info.Key == tag && info.Docker {
				return true
			}
		}
	}
	return false
}

func validTag(tag string) bool {
	for _, info := range Tags {
		if info.Key == tag {
			return true
		}
	}
	return false
}

// Dir là thư mục của chủ đề, tính từ gốc repo.
func (t Topic) Dir() string { return filepath.Join("topics", t.ID+"-"+t.Slug) }

var GroupOrder = []string{"db", "concurrency", "reliability", "performance", "design", "security"}

var GroupTitle = map[string]string{
	"db":          "Database sâu",
	"concurrency": "Concurrency trong Go",
	"reliability": "Độ tin cậy trong hệ thống phân tán",
	"performance": "Cache và hiệu năng",
	"design":      "Thiết kế hệ thống",
	"security":    "Bảo mật mức hệ thống",
}

// StatusRe khớp dòng trạng thái ở đầu README của chủ đề.
var StatusRe = regexp.MustCompile(`<!--\s*status:\s*(\w+)\s*-->\s*\n?`)

// PreparedRe khớp dòng đánh dấu "bài đã soạn sẵn" ở đầu README. Tách khỏi status vì soạn xong
// không có nghĩa là đã học. Test trong cmd/labui kiểm tra dấu này khớp với bài học thật có trong code.
var PreparedRe = regexp.MustCompile(`<!--\s*prepared:\s*yes\s*-->\s*\n?`)

// Load đọc docs/topics.txt dưới root và điền Status từ README (mặc định todo).
func Load(root string) ([]Topic, error) {
	f, err := os.Open(filepath.Join(root, "docs", "topics.txt"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Topic
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := strings.SplitN(line, "|", 7)
		if len(p) != 7 {
			return nil, fmt.Errorf("dòng sai định dạng (cần id|slug|group|level|tags|title|goal): %q", line)
		}
		t := Topic{ID: p[0], Slug: p[1], Group: p[2], Level: p[3], Title: p[5], Goal: p[6]}
		for _, tag := range strings.Split(p[4], ",") {
			tag = strings.TrimSpace(tag)
			if tag == "" {
				continue
			}
			if !validTag(tag) {
				return nil, fmt.Errorf("chủ đề %s: tag không biết %q (xem topics.Tags)", t.ID, tag)
			}
			t.Tags = append(t.Tags, tag)
		}
		if len(t.Tags) == 0 {
			return nil, fmt.Errorf("chủ đề %s: chưa có tag", t.ID)
		}
		t.Status, t.Prepared = readMarks(root, t)
		out = append(out, t)
	}
	return out, sc.Err()
}

// readMarks đọc hai dòng đánh dấu ở đầu README của chủ đề.
func readMarks(root string, t Topic) (status string, prepared bool) {
	b, err := os.ReadFile(filepath.Join(root, t.Dir(), "README.md"))
	if err != nil {
		return "todo", false
	}
	status = "todo"
	if m := StatusRe.FindSubmatch(b); m != nil {
		status = string(m[1])
	}
	return status, PreparedRe.Match(b)
}

// StripMarks bỏ các dòng đánh dấu để hiển thị README.
func StripMarks(readme string) string {
	return PreparedRe.ReplaceAllString(StatusRe.ReplaceAllString(readme, ""), "")
}

// Find tìm chủ đề theo ID.
func Find(list []Topic, id string) (Topic, bool) {
	for _, t := range list {
		if t.ID == id {
			return t, true
		}
	}
	return Topic{}, false
}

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
	Status                              string // todo | doing | done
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
		p := strings.SplitN(line, "|", 6)
		if len(p) != 6 {
			return nil, fmt.Errorf("dòng sai định dạng: %q", line)
		}
		t := Topic{ID: p[0], Slug: p[1], Group: p[2], Level: p[3], Title: p[4], Goal: p[5]}
		t.Status = ReadStatus(root, t)
		out = append(out, t)
	}
	return out, sc.Err()
}

func ReadStatus(root string, t Topic) string {
	b, err := os.ReadFile(filepath.Join(root, t.Dir(), "README.md"))
	if err != nil {
		return "todo"
	}
	if m := StatusRe.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return "todo"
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

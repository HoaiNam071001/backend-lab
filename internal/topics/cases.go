package topics

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Case là một sự cố thật (hoặc bài học thiết kế) đã được công bố, gắn với các chủ đề.
type Case struct {
	ID       string   `json:"id"`
	Year     string   `json:"year"`
	Company  string   `json:"company"`
	Title    string   `json:"title"`
	URL      string   `json:"url"`
	Topics   []string `json:"topics"`
	Summary  string   `json:"summary"`
	Exercise string   `json:"exercise"`
}

// LoadCases đọc docs/cases.txt. Không có file thì trả danh sách rỗng.
func LoadCases(root string) ([]Case, error) {
	f, err := os.Open(filepath.Join(root, "docs", "cases.txt"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Case
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := strings.SplitN(line, "|", 8)
		if len(p) != 8 {
			return nil, fmt.Errorf("cases.txt: dòng sai định dạng (cần 8 trường): %.60q", line)
		}
		var ts []string
		for _, t := range strings.Split(p[5], ",") {
			if t = strings.TrimSpace(t); t != "" {
				ts = append(ts, t)
			}
		}
		out = append(out, Case{ID: p[0], Year: p[1], Company: p[2], Title: p[3], URL: p[4], Topics: ts, Summary: p[6], Exercise: p[7]})
	}
	return out, sc.Err()
}

// CasesFor trả các sự cố liên quan tới chủ đề id.
func CasesFor(cases []Case, id string) []Case {
	out := []Case{}
	for _, c := range cases {
		for _, t := range c.Topics {
			if t == id {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

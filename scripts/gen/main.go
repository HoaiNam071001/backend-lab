// Command gen đọc docs/topics.txt rồi:
//   - tạo topics/NN-slug/{README.md,NOTES.md} nếu chưa có (không ghi đè)
//   - tạo lại docs/PLAN.md, lấy trạng thái từ dòng "<!-- status: ... -->" của từng README
//
// Chạy: make gen
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type topic struct {
	ID, Slug, Group, Level, Title, Goal string
}

func (t topic) Dir() string { return filepath.Join("topics", t.ID+"-"+t.Slug) }

var groupOrder = []string{"db", "concurrency", "reliability", "performance", "design", "security"}

var groupTitle = map[string]string{
	"db":          "Database sâu",
	"concurrency": "Concurrency trong Go",
	"reliability": "Độ tin cậy trong hệ thống phân tán",
	"performance": "Cache và hiệu năng",
	"design":      "Thiết kế hệ thống",
	"security":    "Bảo mật mức hệ thống",
}

var statusRe = regexp.MustCompile(`<!--\s*status:\s*(\w+)\s*-->`)

func main() {
	topics, err := load("docs/topics.txt")
	if err != nil {
		fatal(err)
	}
	for _, t := range topics {
		if err := scaffold(t); err != nil {
			fatal(err)
		}
	}
	if err := writePlan(topics); err != nil {
		fatal(err)
	}
	fmt.Printf("ok: %d chủ đề\n", len(topics))
}

func load(path string) ([]topic, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []topic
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
		out = append(out, topic{p[0], p[1], p[2], p[3], p[4], p[5]})
	}
	return out, sc.Err()
}

func scaffold(t topic) error {
	if err := os.MkdirAll(t.Dir(), 0o755); err != nil {
		return err
	}
	readme := filepath.Join(t.Dir(), "README.md")
	if _, err := os.Stat(readme); os.IsNotExist(err) {
		body := fmt.Sprintf(`<!-- status: todo -->
# %s. %s

- Nhóm: %s
- Mức độ: %s

## Mục tiêu

%s.

## Việc cần làm

- [ ] Viết bản naive (cố ý làm ngây thơ hoặc sai) trong `+"`naive/`"+`
- [ ] Viết test hoặc script tái hiện vấn đề, có kết quả chứng minh
- [ ] Viết bản đã sửa trong `+"`solution/`"+`, thử ít nhất hai cách nếu có
- [ ] Đo trước và sau (benchmark, load test, hoặc EXPLAIN), ghi số liệu vào NOTES.md
- [ ] Điền NOTES.md: vấn đề, các cách đã thử, cách chọn và vì sao, đánh đổi

## Xong khi

Có test hoặc số liệu chứng minh vấn đề tồn tại ở bản naive và biến mất ở bản solution.
`, t.ID, t.Title, groupTitle[t.Group], t.Level, strings.TrimSuffix(t.Goal, "."))
		if err := os.WriteFile(readme, []byte(body), 0o644); err != nil {
			return err
		}
	}
	notes := filepath.Join(t.Dir(), "NOTES.md")
	if _, err := os.Stat(notes); os.IsNotExist(err) {
		body := fmt.Sprintf(`# Ghi chú: %s

## Vấn đề

(Chuyện gì sai, trong điều kiện nào, hậu quả ở production.)

## Tái hiện

(Cách chạy và kết quả quan sát được.)

## Các cách đã thử

| Cách | Ưu | Nhược | Số liệu |
|---|---|---|---|
|  |  |  |  |

## Cách chọn và vì sao

## Đánh đổi và khi nào không dùng

## Tài liệu đã đọc
`, t.Title)
		if err := os.WriteFile(notes, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func status(t topic) string {
	b, err := os.ReadFile(filepath.Join(t.Dir(), "README.md"))
	if err != nil {
		return "todo"
	}
	if m := statusRe.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return "todo"
}

func writePlan(topics []topic) error {
	var sb strings.Builder
	done := 0
	for _, t := range topics {
		if status(t) == "done" {
			done++
		}
	}
	sb.WriteString("# Kế hoạch\n\n")
	sb.WriteString("File này được sinh tự động từ `docs/topics.txt`. Đừng sửa tay, chạy `make gen`.\n\n")
	sb.WriteString(fmt.Sprintf("Tiến độ: **%d/%d** chủ đề xong.\n\n", done, len(topics)))
	sb.WriteString("Đổi trạng thái bằng cách sửa dòng `<!-- status: todo|doing|done -->` ở đầu README của chủ đề.\n\n")
	sb.WriteString("## Thứ tự nên làm trước\n\n")
	sb.WriteString("`05` isolation level, `06` deadlock, `12` race condition, `13` lock bi quan và lạc quan, `19` idempotency key, `23` outbox, `31` cache stampede. ")
	sb.WriteString("Đây là bộ hay gặp nhất khi phỏng vấn backend và hay gây lỗi thật nhất ở production.\n\n")
	for _, g := range groupOrder {
		sb.WriteString("## " + groupTitle[g] + "\n\n")
		sb.WriteString("| | # | Chủ đề | Mức | Trạng thái |\n|---|---|---|---|---|\n")
		for _, t := range topics {
			if t.Group != g {
				continue
			}
			st := status(t)
			box := "[ ]"
			if st == "done" {
				box = "[x]"
			}
			sb.WriteString(fmt.Sprintf("| %s | %s | [%s](../%s/README.md) | %s | %s |\n",
				box, t.ID, t.Title, filepath.ToSlash(t.Dir()), t.Level, st))
		}
		sb.WriteString("\n")
	}
	return os.WriteFile("docs/PLAN.md", []byte(sb.String()), 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "lỗi:", err)
	os.Exit(1)
}

// Command gen đọc docs/topics.txt rồi:
//   - tạo topics/NN-slug/{README.md,NOTES.md} nếu chưa có (không ghi đè)
//   - tạo lại docs/PLAN.md, lấy trạng thái từ dòng "<!-- status: ... -->" của từng README
//
// Chạy từ gốc repo: make gen
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/HoaiNam071001/backend-lab/internal/topics"
)

func main() {
	list, err := topics.Load(".")
	if err != nil {
		fatal(err)
	}
	for _, t := range list {
		if err := scaffold(t); err != nil {
			fatal(err)
		}
	}
	// Đọc lại để lấy trạng thái sau khi scaffold.
	list, err = topics.Load(".")
	if err != nil {
		fatal(err)
	}
	cases, err := topics.LoadCases(".")
	if err != nil {
		fatal(err)
	}
	if err := checkCases(list, cases); err != nil {
		fatal(err)
	}
	if err := writePlan(list, cases); err != nil {
		fatal(err)
	}
	if err := writeCases(list, cases); err != nil {
		fatal(err)
	}
	fmt.Printf("ok: %d chủ đề, %d sự cố\n", len(list), len(cases))
}

func scaffold(t topics.Topic) error {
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
`, t.ID, t.Title, topics.GroupTitle[t.Group], t.Level, strings.TrimSuffix(t.Goal, "."))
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

// checkCases báo lỗi nếu một sự cố trỏ tới chủ đề không tồn tại.
func checkCases(list []topics.Topic, cases []topics.Case) error {
	for _, c := range cases {
		for _, id := range c.Topics {
			if _, ok := topics.Find(list, id); !ok {
				return fmt.Errorf("sự cố %s trỏ tới chủ đề %s không tồn tại", c.ID, id)
			}
		}
	}
	return nil
}

func caseLinks(cases []topics.Case, id string) string {
	var parts []string
	for _, c := range topics.CasesFor(cases, id) {
		parts = append(parts, fmt.Sprintf("[%s %s](CASE_STUDIES.md#%s)", c.Company, c.Year, c.ID))
	}
	return strings.Join(parts, ", ")
}

func writeCases(list []topics.Topic, cases []topics.Case) error {
	var sb strings.Builder
	sb.WriteString("# Sự cố thật và bài học\n\n")
	sb.WriteString("File này được sinh tự động từ `docs/cases.txt`. Đừng sửa tay, chạy `make gen`.\n\n")
	sb.WriteString("Mỗi sự cố có link postmortem gốc, tóm tắt, các chủ đề liên quan, và một bài tập tái hiện thu nhỏ để làm trong lab. ")
	sb.WriteString("Đọc bản gốc trước, tóm tắt ở đây chỉ để định hướng.\n\n")
	sb.WriteString("Tìm thêm postmortem:\n\n")
	sb.WriteString("- [danluu/post-mortems](https://github.com/danluu/post-mortems): danh sách lớn nhất, chia theo loại lỗi\n")
	sb.WriteString("- [postmortems.app](https://postmortems.app): cùng dữ liệu, có phân loại và tìm kiếm\n")
	sb.WriteString("- [Cloudflare blog, thẻ post-mortem](https://blog.cloudflare.com/tag/post-mortem/): postmortem chi tiết, thường ra trong 24 giờ\n")
	sb.WriteString("- [GitHub availability reports](https://github.blog/tag/github-availability-report/): báo cáo hằng tháng\n")
	sb.WriteString("- Bài kỹ thuật của các công ty: Stripe, Discord, Figma, Shopify, Uber, Netflix\n\n")
	sb.WriteString("| Năm | Công ty | Sự cố | Chủ đề |\n|---|---|---|---|\n")
	for _, c := range cases {
		var ts []string
		for _, id := range c.Topics {
			ts = append(ts, id)
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | [%s](#%s) | %s |\n", c.Year, c.Company, c.Title, c.ID, strings.Join(ts, ", ")))
	}
	sb.WriteString("\n")
	for _, c := range cases {
		sb.WriteString(fmt.Sprintf("<a id=\"%s\"></a>\n\n## %s %s: %s\n\n", c.ID, c.Company, c.Year, c.Title))
		sb.WriteString(fmt.Sprintf("Postmortem: %s\n\n", c.URL))
		sb.WriteString(c.Summary + "\n\n")
		sb.WriteString("**Bài tập tái hiện:** " + c.Exercise + "\n\n")
		sb.WriteString("**Chủ đề liên quan:** ")
		var ts []string
		for _, id := range c.Topics {
			t, _ := topics.Find(list, id)
			ts = append(ts, fmt.Sprintf("[%s. %s](../%s/README.md)", t.ID, t.Title, filepath.ToSlash(t.Dir())))
		}
		sb.WriteString(strings.Join(ts, ", ") + "\n\n")
	}
	return os.WriteFile("docs/CASE_STUDIES.md", []byte(sb.String()), 0o644)
}

func writePlan(list []topics.Topic, cases []topics.Case) error {
	var sb strings.Builder
	done, prepared := 0, 0
	for _, t := range list {
		if t.Prepared {
			prepared++
		}
		if t.Status == "done" {
			done++
		}
	}
	sb.WriteString("# Kế hoạch\n\n")
	sb.WriteString("File này được sinh tự động từ `docs/topics.txt`. Đừng sửa tay, chạy `make gen`.\n\n")
	sb.WriteString(fmt.Sprintf("Tiến độ: **%d/%d** chủ đề xong. Đã soạn sẵn bài học: **%d/%d**.\n\n", done, len(list), prepared, len(list)))
	sb.WriteString("Đổi trạng thái bằng cách sửa dòng `<!-- status: todo|doing|done -->` ở đầu README của chủ đề. ")
	sb.WriteString("Dòng `<!-- prepared: yes -->` (cột **Bài soạn**) nghĩa là đã có sẵn thí nghiệm và bài học, không liên quan tới việc bạn đã học hay chưa.\n\n")
	sb.WriteString("## Thứ tự nên làm trước\n\n")
	sb.WriteString("`05` isolation level, `06` deadlock, `12` race condition, `13` lock bi quan và lạc quan, `19` idempotency key, `23` outbox, `31` cache stampede. ")
	sb.WriteString("Đây là bộ hay gặp nhất khi phỏng vấn backend và hay gây lỗi thật nhất ở production.\n\n")
	sb.WriteString("Cột **Cần** là thứ phải có để chạy bài: `go` nghĩa là chỉ cần Go, không cần Docker. 🐳 là cần chạy dịch vụ bằng Docker (`make up`).\n\n")
	sb.WriteString("Cột **Sự cố thật** trỏ tới postmortem đã công bố, xem [CASE_STUDIES.md](CASE_STUDIES.md). Công nghệ nên học: [TECH.md](TECH.md).\n\n")
	for _, g := range topics.GroupOrder {
		sb.WriteString("## " + topics.GroupTitle[g] + "\n\n")
		sb.WriteString("| | # | Chủ đề | Mức | Cần | Bài soạn | Trạng thái | Sự cố thật |\n|---|---|---|---|---|---|---|---|\n")
		for _, t := range list {
			if t.Group != g {
				continue
			}
			box := "[ ]"
			if t.Status == "done" {
				box = "[x]"
			}
			ready := ""
			if t.Prepared {
				ready = "📘 đã soạn"
			}
			sb.WriteString(fmt.Sprintf("| %s | %s | [%s](../%s/README.md) | %s | %s | %s | %s | %s |\n",
				box, t.ID, t.Title, filepath.ToSlash(t.Dir()), t.Level, tagCell(t), ready, t.Status, caseLinks(cases, t.ID)))
		}
		sb.WriteString("\n")
	}
	return os.WriteFile("docs/PLAN.md", []byte(sb.String()), 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "lỗi:", err)
	os.Exit(1)
}

// tagCell in các tag của chủ đề, thêm 🐳 nếu cần Docker.
func tagCell(t topics.Topic) string {
	parts := make([]string, len(t.Tags))
	for i, tag := range t.Tags {
		parts[i] = "`" + tag + "`"
	}
	cell := strings.Join(parts, " ")
	if t.NeedsDocker() {
		cell = "🐳 " + cell
	}
	return cell
}

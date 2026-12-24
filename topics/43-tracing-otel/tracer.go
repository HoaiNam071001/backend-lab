package tracing

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// span là một đoạn việc: ai làm, bắt đầu và kết thúc lúc nào, do ai gọi. OpenTelemetry cũng lưu đúng những thứ này.
type span struct {
	traceID, id, parent string
	name                string
	start, end          time.Time
}

func (s span) dur() time.Duration { return s.end.Sub(s.start) }

func newID(bytes int) string {
	b := make([]byte, bytes)
	_, _ = rand.Read(b) // không bao giờ trả lỗi từ Go 1.24
	return hex.EncodeToString(b)
}

// Header traceparent theo chuẩn W3C: phiên bản - mã trace - mã span đang gọi - cờ.
func (s span) traceparent() string { return "00-" + s.traceID + "-" + s.id + "-01" }

func parseTraceparent(h string) (traceID, parent string, ok bool) {
	p := strings.Split(h, "-")
	if len(p) != 4 || len(p[1]) != 32 || len(p[2]) != 16 {
		return "", "", false
	}
	return p[1], p[2], true
}

// collector gom span từ mọi dịch vụ. Ngoài đời là Jaeger, Tempo...
type collector struct {
	mu    sync.Mutex
	spans []span
}

// begin mở span. Có traceparent hợp lệ thì nối vào trace đó, không thì mở trace mới.
func (c *collector) begin(name, header string) *span {
	s := &span{id: newID(8), name: name, start: time.Now()}
	var ok bool
	if s.traceID, s.parent, ok = parseTraceparent(header); !ok {
		s.traceID, s.parent = newID(16), ""
	}
	return s
}

func (c *collector) finish(s *span) {
	s.end = time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.spans = append(c.spans, *s)
}

func (c *collector) traces() map[string][]span {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string][]span{}
	for _, s := range c.spans {
		out[s.traceID] = append(out[s.traceID], s)
	}
	return out
}

// selfTime là thời gian của riêng span này, trừ đi phần chờ các span con. Đây mới là con số chỉ ra thủ phạm.
func selfTime(s span, all []span) time.Duration {
	d := s.dur()
	for _, x := range all {
		if x.parent == s.id {
			d -= x.dur()
		}
	}
	return d
}

// waterfall vẽ trace thành các thanh ngang, thụt vào theo ai gọi ai.
func waterfall(spans []span) (lines []string) {
	slices.SortFunc(spans, func(a, b span) int { return a.start.Compare(b.start) })
	root := spans[0]
	const width = 40
	var draw func(s span, depth int)
	draw = func(s span, depth int) {
		scale := func(t time.Time) int {
			return min(width, int(float64(width)*float64(t.Sub(root.start))/float64(max(1, root.dur()))))
		}
		from, to := scale(s.start), scale(s.end)
		bar := strings.Repeat("·", from) + strings.Repeat("█", max(1, to-from))
		lines = append(lines, fmt.Sprintf("%-22s %-41s %4d ms", strings.Repeat("  ", depth)+s.name, bar, s.dur().Milliseconds()))
		for _, x := range spans {
			if x.parent == s.id {
				draw(x, depth+1)
			}
		}
	}
	draw(root, 0)
	return lines
}

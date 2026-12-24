package pprofiling

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"slices"
	"strings"
)

// File này đọc định dạng mà runtime/pprof ghi ra (protobuf nén gzip) ở mức tối thiểu, để giao diện in được
// bảng "hàm nào tốn nhất" ngay trong thí nghiệm. Ngoài đời thì dùng `go tool pprof`, đừng tự viết.

// field là một trường protobuf: num là số hiệu, n là giá trị kiểu số, b là nội dung kiểu bytes.
type field struct {
	num int
	n   uint64
	b   []byte
}

func fields(b []byte, fn func(field)) {
	for len(b) > 0 {
		tag, k := binary.Uvarint(b)
		if k <= 0 {
			return
		}
		b = b[k:]
		f := field{num: int(tag >> 3)}
		v, k := binary.Uvarint(b)
		if k <= 0 {
			return
		}
		b = b[k:]
		switch tag & 7 {
		case 0:
			f.n = v
		case 2:
			if v > uint64(len(b)) {
				return
			}
			f.b, b = b[:v], b[v:]
		default:
			return // pprof không dùng kiểu khác
		}
		fn(f)
	}
}

// nums đọc một trường số lặp lại, dạng gộp (packed) hoặc từng số một.
func nums(f field, out []uint64) []uint64 {
	if f.b == nil {
		return append(out, f.n)
	}
	for b := f.b; len(b) > 0; {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			break
		}
		out, b = append(out, v), b[k:]
	}
	return out
}

// profile là tổng theo tên hàm, đơn vị nano giây (CPU đã dùng, hoặc thời gian người khác phải chờ khóa).
type profile struct {
	total int64
	cum   map[string]int64 // tính cả những hàm mà nó gọi
}

func readProfile(gz []byte) (*profile, error) {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	type sample struct {
		locs, vals []uint64
	}
	var (
		samples []sample
		locs    = map[uint64][]uint64{} // location → các function (nhiều khi có hàm inline)
		funcs   = map[uint64]uint64{}   // function → vị trí tên trong strs
		strs    []string
	)
	fields(raw, func(f field) {
		switch f.num {
		case 2:
			var s sample
			fields(f.b, func(g field) {
				switch g.num {
				case 1:
					s.locs = nums(g, s.locs)
				case 2:
					s.vals = nums(g, s.vals)
				}
			})
			samples = append(samples, s)
		case 4:
			var id uint64
			var fns []uint64
			fields(f.b, func(g field) {
				switch g.num {
				case 1:
					id = g.n
				case 4:
					fields(g.b, func(h field) {
						if h.num == 1 {
							fns = append(fns, h.n)
						}
					})
				}
			})
			locs[id] = fns
		case 5:
			var id, name uint64
			fields(f.b, func(g field) {
				switch g.num {
				case 1:
					id = g.n
				case 2:
					name = g.n
				}
			})
			funcs[id] = name
		case 6:
			strs = append(strs, string(f.b))
		}
	})
	p := &profile{cum: map[string]int64{}}
	for _, s := range samples {
		if len(s.vals) < 2 {
			continue
		}
		v := int64(s.vals[1]) // [số mẫu, nano giây]
		p.total += v
		seen := map[string]bool{} // hàm đệ quy chỉ tính một lần mỗi mẫu
		for _, l := range s.locs {
			for _, fn := range locs[l] {
				if i := funcs[fn]; i < uint64(len(strs)) && !seen[strs[i]] {
					seen[strs[i]] = true
					p.cum[strs[i]] += v
				}
			}
		}
	}
	return p, nil
}

// since trừ đi số liệu của lần chụp trước. Mutex profile cộng dồn từ lúc chương trình bật.
func (p *profile) since(old *profile) *profile {
	d := &profile{total: p.total - old.total, cum: map[string]int64{}}
	for k, v := range p.cum {
		if v -= old.cum[k]; v > 0 {
			d.cum[k] = v
		}
	}
	return d
}

// pct là phần trăm của mọi hàm có tên kết thúc bằng suffix.
func (p *profile) pct(suffix string) float64 {
	var v int64
	for name, x := range p.cum {
		if strings.HasSuffix(name, suffix) {
			v = max(v, x)
		}
	}
	return 100 * float64(v) / float64(max(1, p.total))
}

type row struct {
	name string
	pct  float64
}

// interesting giữ lại hàm của code đang đo và thư viện nó gọi, bỏ khung thí nghiệm và nội bộ runtime (trừ GC).
func interesting(name string) bool {
	if name == gcWorker {
		return true
	}
	for _, x := range []string{"cpuProfile", "burn", "runCPU", "runMutex", "-fm", ".func"} {
		if strings.Contains(name, x) {
			return false
		}
	}
	for _, x := range []string{"regexp.", "fmt.", "strings.", "strconv.", "sync.(*Mutex)"} {
		if strings.HasPrefix(name, x) {
			return true
		}
	}
	return strings.Contains(name, "pprof-profiling.")
}

const gcWorker = "runtime.gcBgMarkWorker" // các goroutine nền đi đánh dấu object còn sống

// top trả n hàm tốn nhất.
func (p *profile) top(n int) []row {
	var rows []row
	for name, v := range p.cum {
		if !interesting(name) || v*1000 < p.total { // dưới 0,1% thì khỏi hiện
			continue
		}
		rows = append(rows, row{name[strings.LastIndex(name, "/")+1:], 100 * float64(v) / float64(max(1, p.total))})
	}
	slices.SortFunc(rows, func(a, b row) int {
		if a.pct != b.pct {
			if a.pct > b.pct {
				return -1
			}
			return 1
		}
		return strings.Compare(a.name, b.name)
	})
	return rows[:min(n, len(rows))]
}

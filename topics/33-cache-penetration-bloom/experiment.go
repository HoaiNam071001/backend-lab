// Package penetration: chủ đề 33. Hỏi những thứ không tồn tại: cache không giúp được gì, bloom filter thì có.
package penetration

import (
	"context"
	"embed"
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	products := lab.Param{Key: "products", Label: "Số sản phẩm có thật", Default: 100000, Min: 10000, Max: 1000000}
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "33", ID: "missing", Order: 1, Badge: "Cơ bản",
		Title:       "Hỏi 50.000 sản phẩm không có thật",
		Description: "Một con bot quét mã ngẫu nhiên. Cache không bao giờ trúng, request nào cũng xuống database.",
		Params: []lab.Param{products,
			{Key: "requests", Label: "Request của bot", Default: 50000, Min: 10000, Max: 500000},
		},
		Variants: []lab.Variant{
			{ID: "cache-aside", Label: "Có thì cache, không có thì thôi", Kind: "naive"},
			{ID: "cache-null", Label: "Cache luôn câu trả lời \"không có\"", Kind: "naive"},
			{ID: "bloom", Label: "Bloom filter đứng trước", Kind: "solution"},
		},
		Run: runMissing,
	}, lessonFS, "lesson/missing"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "33", ID: "tuning", Order: 2, Badge: "Dùng cho đúng",
		Title:       "Bloom filter quá nhỏ, và bloom filter bị quên",
		Description: "Hai cách làm hỏng một bloom filter: cho nó quá ít bộ nhớ, và quên báo khi có sản phẩm mới.",
		Params: []lab.Param{products,
			{Key: "bits", Label: "Số bit cho mỗi sản phẩm", Help: "Không dùng cho bản quá nhỏ (luôn là 2)", Default: 10, Min: 9, Max: 20},
		},
		Variants: []lab.Variant{
			{ID: "too-small", Label: "Chỉ 2 bit mỗi sản phẩm", Kind: "naive"},
			{ID: "not-updated", Label: "Đủ bit, quên thêm sản phẩm mới", Kind: "naive"},
			{ID: "right", Label: "Đủ bit, thêm ngay khi tạo", Kind: "solution"},
		},
		Run: runTuning,
	}, lessonFS, "lesson/tuning"))
}

// Bloom trả lời "có thể có" hoặc "chắc chắn không". Không bao giờ nói "không" với thứ đã thêm vào.
type Bloom struct {
	bits   []uint64
	size   uint64
	hashes int
}

// NewBloom cho n phần tử, mỗi phần tử bitsPer bit. Số hàm băm tốt nhất là bitsPer × ln 2.
func NewBloom(n, bitsPer int) *Bloom {
	size := uint64(n * bitsPer)
	return &Bloom{bits: make([]uint64, size/64+1), size: size, hashes: max(1, int(math.Round(float64(bitsPer)*math.Ln2)))}
}

// mix trộn đều các bit (splitmix64).
func mix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// each đi qua các vị trí bit của id. Hai hàm băm cộng dồn là đủ để có bao nhiêu vị trí tùy ý.
func (b *Bloom) each(id uint64, visit func(word, bit uint64) bool) bool {
	h1, h2 := mix(id), mix(^id)|1
	for i := range uint64(b.hashes) {
		pos := (h1 + i*h2) % b.size
		if !visit(pos/64, 1<<(pos%64)) {
			return false
		}
	}
	return true
}

func (b *Bloom) Add(id uint64) {
	b.each(id, func(w, bit uint64) bool { b.bits[w] |= bit; return true })
}

func (b *Bloom) MayContain(id uint64) bool {
	return b.each(id, func(w, bit uint64) bool { return b.bits[w]&bit != 0 })
}

func (b *Bloom) KB() float64 { return float64(len(b.bits)) * 8 / 1024 }

func fill(n, bitsPer int) *Bloom {
	b := NewBloom(n, bitsPer)
	for id := range n {
		b.Add(uint64(id + 1))
	}
	return b
}

// fakeID là mã không có thật: luôn lớn hơn mọi mã có thật.
func fakeID(rng *rand.Rand) uint64 { return 1<<40 + rng.Uint64N(1<<50) }

// ---------- bài 1 ----------

func runMissing(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	n, bot := p["products"], p["requests"]
	exists := func(id uint64) bool { return id >= 1 && id <= uint64(n) }
	rng := rand.New(rand.NewPCG(1, 2))
	cache := map[uint64]bool{}
	queries, junk := 0, 0
	var bloom *Bloom
	if variant == "bloom" {
		bloom = fill(n, 10)
		em.Logf("Bloom filter cho %d sản phẩm: %.0f KB", n, bloom.KB())
	}
	for range bot {
		id := fakeID(rng)
		if bloom != nil && !bloom.MayContain(id) {
			continue // chắc chắn không có, trả 404 ngay
		}
		if _, hit := cache[id]; hit {
			continue
		}
		queries++
		if exists(id) {
			cache[id] = true
		} else if variant == "cache-null" {
			cache[id] = false
			junk++
		}
	}
	em.Logf("%d request của bot, %d câu query xuống database, %d mục rác trong cache", bot, queries, junk)
	pct := 100 * float64(queries) / float64(bot)
	good := pct <= 5
	summary := fmt.Sprintf("Đúng: chỉ %.1f%% request của bot chạm tới database.", pct)
	if !good {
		summary = fmt.Sprintf("Sai: %.0f%% request của bot xuống thẳng database.", pct)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "queries", Label: "Query xuống database", Value: float64(queries), Bad: !good},
		{Key: "junk", Label: "Mục rác trong cache", Value: float64(junk), Bad: junk > 0},
	}}, nil
}

// ---------- bài 2 ----------

func runTuning(_ context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const tries = 100_000
	n, bits := p["products"], p["bits"]
	if variant == "too-small" {
		bits = 2
	}
	b := fill(n, bits)
	added := n / 100 // sản phẩm mới tạo trong ngày
	refused := 0
	for i := range added {
		id := uint64(n + i + 1)
		if variant != "not-updated" {
			b.Add(id)
		}
		if !b.MayContain(id) {
			refused++
		}
	}
	rng := rand.New(rand.NewPCG(3, 4))
	wrong := 0
	for range tries {
		if b.MayContain(fakeID(rng)) {
			wrong++
		}
	}
	fp := 100 * float64(wrong) / tries
	em.Logf("%.0f KB, %d hàm băm. Đoán nhầm \"có thể có\": %.2f%%", b.KB(), b.hashes, fp)
	em.Logf("%d sản phẩm mới, %d cái bị báo là không tồn tại", added, refused)
	good := fp <= 2 && refused == 0
	summary := fmt.Sprintf("Đúng: %.0f KB, đoán nhầm %.1f%%, không từ chối sản phẩm thật nào.", b.KB(), fp)
	if refused > 0 {
		summary = fmt.Sprintf("Sai: %d sản phẩm mới có thật mà khách mở ra thấy 404.", refused)
	} else if !good {
		summary = fmt.Sprintf("Sai: %.0f%% mã giả vẫn lọt qua, gần như không lọc được gì.", fp)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "fp", Label: "Mã giả lọt qua", Value: fp, Unit: "%", Bad: fp > 2},
		{Key: "refused", Label: "Sản phẩm thật bị báo 404", Value: float64(refused), Bad: refused > 0},
		{Key: "kb", Label: "Bộ nhớ", Value: b.KB(), Unit: "KB"},
	}}, nil
}

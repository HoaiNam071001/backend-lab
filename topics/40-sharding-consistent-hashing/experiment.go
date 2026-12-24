// Package sharding: chủ đề 40. Chia dữ liệu ra nhiều máy: thêm máy thì phải dời bao nhiêu, và chọn shard key sao cho đều.
package sharding

import (
	"cmp"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/binary"
	"fmt"
	"slices"
	"sort"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "40", ID: "add-node", Order: 1, Badge: "Consistent hashing",
		Title:       "Thêm một máy, dời cả kho",
		Description: "Dữ liệu chia trên vài máy theo hash. Thêm một máy nữa thì bao nhiêu key phải đổi chỗ?",
		Params: []lab.Param{
			{Key: "keys", Label: "Số key", Default: 100000, Min: 10000, Max: 1000000},
			{Key: "nodes", Label: "Số máy ban đầu", Default: 4, Min: 2, Max: 50},
			{Key: "vnodes", Label: "Số điểm mỗi máy trên vòng", Help: "Chỉ dùng cho bản nhiều điểm", Default: 200, Min: 50, Max: 1000},
		},
		Variants: []lab.Variant{
			{ID: "modulo", Label: "hash % số máy", Kind: "naive"},
			{ID: "ring-one", Label: "Vòng hash, mỗi máy một điểm", Kind: "naive"},
			{ID: "ring", Label: "Vòng hash, mỗi máy nhiều điểm", Kind: "solution"},
			{ID: "rendezvous", Label: "Chấm điểm từng máy (rendezvous)", Kind: "solution"},
		},
		Run: runAddNode,
	}, lessonFS, "lesson/add-node"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "40", ID: "shard-key", Order: 2, Badge: "Chọn shard key",
		Title:       "Một khách hàng to bằng cả ngàn khách khác",
		Description: "Bảng đơn hàng chia ra 8 shard. Chia theo ngày, theo khách, hay theo mã đơn?",
		Params: []lab.Param{
			{Key: "shards", Label: "Số shard", Default: 8, Min: 4, Max: 64},
			{Key: "big_pct", Label: "Khách lớn nhất chiếm (% đơn)", Default: 30, Min: 20, Max: 50},
			{Key: "buckets", Label: "Chia khách lớn thành mấy phần", Default: 4, Min: 1, Max: 64},
		},
		Variants: []lab.Variant{
			{ID: "by-day", Label: "Theo ngày tạo", Kind: "naive"},
			{ID: "by-tenant", Label: "Theo khách hàng", Kind: "naive"},
			{ID: "by-order", Label: "Theo mã đơn", Kind: "naive"},
			{ID: "tenant-bucket", Label: "Theo khách, riêng khách lớn chia nhỏ", Kind: "solution"},
		},
		Run: runShardKey,
	}, lessonFS, "lesson/shard-key"))
}

func hash(s string) uint64 {
	h := sha256.Sum256([]byte(s))
	return binary.BigEndian.Uint64(h[:8])
}

// mix trộn hai số thành một số trông ngẫu nhiên (splitmix64), rẻ hơn băm lại chuỗi.
func mix(a, b uint64) uint64 {
	x := a ^ (b * 0x9e3779b97f4a7c15)
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// ---------- bài 1 ----------

// placer trả lời: key này nằm ở máy số mấy.
type placer func(key uint64) int

func modulo(nodes int) placer { return func(k uint64) int { return int(k % uint64(nodes)) } }

func ring(nodes, vnodes int) placer {
	type point struct {
		at   uint64
		node int
	}
	points := make([]point, 0, nodes*vnodes)
	for n := range nodes {
		for v := range vnodes {
			points = append(points, point{hash(fmt.Sprintf("node-%d#%d", n, v)), n})
		}
	}
	slices.SortFunc(points, func(a, b point) int { return cmp.Compare(a.at, b.at) })
	return func(k uint64) int {
		i := sort.Search(len(points), func(i int) bool { return points[i].at >= k })
		return points[i%len(points)].node // qua điểm cuối thì vòng về đầu
	}
}

func rendezvous(nodes int) placer {
	ids := make([]uint64, nodes)
	for n := range ids {
		ids[n] = hash(fmt.Sprintf("node-%d", n))
	}
	return func(k uint64) int {
		best, bestScore := 0, uint64(0)
		for n, id := range ids {
			if s := mix(k, id); s >= bestScore {
				best, bestScore = n, s
			}
		}
		return best
	}
}

func runAddNode(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	keys, nodes := p["keys"], p["nodes"]
	build := map[string]func(n int) placer{
		"modulo":     modulo,
		"ring-one":   func(n int) placer { return ring(n, 1) },
		"ring":       func(n int) placer { return ring(n, p["vnodes"]) },
		"rendezvous": rendezvous,
	}[variant]
	before, after := build(nodes), build(nodes+1)
	count := make([]int, nodes+1)
	moved, between := 0, 0
	for i := range keys {
		if i%10000 == 0 && ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		k := hash(fmt.Sprintf("user:%d", i))
		a, b := before(k), after(k)
		count[b]++
		if a != b {
			moved++
			if b != nodes {
				between++ // dời từ máy cũ sang máy cũ: hoàn toàn thừa
			}
		}
	}
	for n, c := range count {
		em.Logf("máy %d giữ %d key (%.1f%%)", n, c, 100*float64(c)/float64(keys))
	}
	movedPct, ideal := 100*float64(moved)/float64(keys), 100/float64(nodes+1)
	skew := float64(slices.Max(count)) * float64(nodes+1) / float64(keys)
	tooMany, uneven := movedPct > 1.5*ideal, skew > 1.4
	summary := fmt.Sprintf("Đúng: chỉ dời %.0f%% key, và các máy chia khá đều.", movedPct)
	switch {
	case tooMany:
		summary = fmt.Sprintf("Sai: phải dời %.0f%% key, trong khi máy mới chỉ cần nhận %.0f%%.", movedPct, ideal)
	case uneven:
		summary = fmt.Sprintf("Sai: máy nặng nhất giữ gấp %.1f lần mức trung bình.", skew)
	}
	return lab.Result{OK: !tooMany && !uneven, Summary: summary, Metrics: []lab.Metric{
		{Key: "moved", Label: "Key phải dời", Value: movedPct, Unit: "%", Bad: tooMany},
		{Key: "ideal", Label: "Tối thiểu phải dời", Value: ideal, Unit: "%"},
		{Key: "between", Label: "Dời giữa các máy cũ (thừa)", Value: float64(between), Bad: between > 0},
		{Key: "skew", Label: "Máy nặng nhất so với trung bình", Value: skew, Unit: "lần", Bad: uneven},
	}}, nil
}

// ---------- bài 2 ----------

func runShardKey(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	const orders, tenants = 200000, 1000
	shards, buckets := p["shards"], min(p["buckets"], p["shards"])
	load := make([]int, shards)
	readFan := 0 // tổng số shard phải hỏi khi mỗi đơn kéo theo một lần xem "đơn của tôi"
	for i := range orders {
		if i%10000 == 0 && ctx.Err() != nil {
			return lab.Result{}, ctx.Err()
		}
		h := hash(fmt.Sprintf("order:%d", i))
		tenant := 0 // khách lớn
		if int(h%100) >= p["big_pct"] {
			tenant = 1 + int(mix(h, 1)%(tenants-1))
		}
		home := int(hash(fmt.Sprintf("tenant:%d", tenant)) % uint64(shards))
		switch variant {
		case "by-day": // các đơn đang ghi đều là của hôm nay
			load[int(hash("2025-11-18")%uint64(shards))]++
			readFan += shards // đơn của một khách rải ở mọi ngày
		case "by-tenant":
			load[home]++
			readFan++
		case "by-order":
			load[int(mix(h, 2)%uint64(shards))]++
			readFan += shards
		case "tenant-bucket":
			if tenant == 0 {
				load[(home+int(mix(h, 3)%uint64(buckets)))%shards]++
				readFan += buckets
			} else {
				load[home]++
				readFan++
			}
		}
	}
	for s, n := range load {
		em.Logf("shard %d nhận %.1f%% lượt ghi", s, 100*float64(n)/orders)
	}
	skew := float64(slices.Max(load)) * float64(shards) / orders
	fan := float64(readFan) / orders
	hot, wide := skew > 1.6, fan > float64(shards)/2
	summary := fmt.Sprintf("Đúng: ghi khá đều, xem đơn của một khách chỉ hỏi trung bình %.1f shard.", fan)
	switch {
	case hot:
		summary = fmt.Sprintf("Sai: shard nóng nhất nhận gấp %.1f lần trung bình.", skew)
	case wide:
		summary = fmt.Sprintf("Sai: ghi rất đều, nhưng xem đơn của một khách phải hỏi cả %.0f shard.", fan)
	}
	return lab.Result{OK: !hot && !wide, Summary: summary, Metrics: []lab.Metric{
		{Key: "skew", Label: "Shard nóng nhất so với trung bình", Value: skew, Unit: "lần", Bad: hot},
		{Key: "max", Label: "Shard nóng nhất nhận", Value: 100 * float64(slices.Max(load)) / orders, Unit: "%", Bad: hot},
		{Key: "fan", Label: "Số shard phải hỏi mỗi lần đọc", Value: fan, Bad: wide},
	}}, nil
}

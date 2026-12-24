// Package envelope: chủ đề 46. Mã hóa dữ liệu lưu trữ: xoay khóa, chống tráo bản mã và lỗi dùng lại nonce.
package envelope

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
)

//go:embed lesson
var lessonFS embed.FS

func init() {
	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "46", ID: "rotate", Order: 1, Badge: "Xoay khóa",
		Title:       "Đổi khóa chính, có phải mã hóa lại cả kho?",
		Description: "Quy định bắt xoay khóa mỗi năm. Kho có hàng triệu tài liệu đã mã hóa.",
		Params: []lab.Param{
			{Key: "docs", Label: "Số tài liệu", Default: 2000, Min: 100, Max: 10000},
			{Key: "doc_kb", Label: "Mỗi tài liệu (KB)", Default: 64, Min: 16, Max: 128},
			{Key: "tenants", Label: "Số khách hàng", Default: 20, Min: 1, Max: 100},
		},
		Variants: []lab.Variant{
			{ID: "direct", Label: "Khóa chính mã hóa thẳng dữ liệu", Kind: "naive"},
			{ID: "per-doc", Label: "Mỗi tài liệu một data key", Kind: "solution"},
			{ID: "per-tenant", Label: "Mỗi khách hàng một data key", Kind: "solution"},
		},
		Run: runRotate,
	}, lessonFS, "lesson/rotate"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "46", ID: "swap", Order: 2, Badge: "Tráo bản mã",
		Title:       "Không đọc được, nhưng tráo được",
		Description: "Kẻ xấu ghi được vào database nhưng không có khóa. Họ chép bản mã số dư của người giàu sang dòng của mình.",
		Variants: []lab.Variant{
			{ID: "plain-gcm", Label: "AES-GCM, không gắn ngữ cảnh", Kind: "naive"},
			{ID: "aad", Label: "AES-GCM có AAD", Kind: "solution"},
		},
		Run: runSwap,
	}, lessonFS, "lesson/swap"))

	lab.Register(lab.WithLesson(&lab.Experiment{
		Topic: "46", ID: "nonce", Order: 3, Badge: "Nonce",
		Title:       "Dùng lại nonce, lộ dữ liệu không cần khóa",
		Description: "AES-GCM cần một nonce cho mỗi lần mã hóa. Để nonce cố định thì chuyện gì xảy ra?",
		Variants: []lab.Variant{
			{ID: "fixed", Label: "Nonce cố định", Kind: "naive"},
			{ID: "random", Label: "Nonce ngẫu nhiên mỗi lần", Kind: "solution"},
		},
		Run: runNonce,
	}, lessonFS, "lesson/nonce"))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func newKey() []byte {
	k := make([]byte, 32)
	_, _ = rand.Read(k) // từ Go 1.24 rand.Read không bao giờ trả lỗi
	return k
}

func gcm(key []byte) cipher.AEAD {
	b, err := aes.NewCipher(key)
	if err != nil {
		panic(err) // chỉ xảy ra khi khóa sai độ dài, tức là lỗi lập trình
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		panic(err)
	}
	return a
}

// seal trả nonce + bản mã. aad không được mã hóa nhưng được xác thực: mở với aad khác thì lỗi.
func seal(key, plain, aad []byte) []byte {
	a := gcm(key)
	nonce := make([]byte, a.NonceSize(), a.NonceSize()+len(plain)+a.Overhead())
	_, _ = rand.Read(nonce)
	return a.Seal(nonce, nonce, plain, aad)
}

func open(key, box, aad []byte) ([]byte, error) {
	a := gcm(key)
	if len(box) < a.NonceSize() {
		return nil, errors.New("bản mã quá ngắn")
	}
	return a.Open(nil, box[:a.NonceSize()], box[a.NonceSize():], aad)
}

// kms giả lập dịch vụ giữ khóa chính: khóa không bao giờ ra khỏi đây, chỉ nhờ nó bọc và mở data key.
type kms struct {
	keys  [][]byte // chỉ số là phiên bản khóa
	calls int
}

func (k *kms) wrap(dek []byte) (box []byte, version int) {
	k.calls++
	version = len(k.keys) - 1
	return seal(k.keys[version], dek, nil), version
}

func (k *kms) unwrap(box []byte, version int) ([]byte, error) {
	k.calls++
	return open(k.keys[version], box, nil)
}

// ---------- bài 1 ----------

type wrapped struct {
	box     []byte
	version int
}

func runRotate(ctx context.Context, variant string, p map[string]int, em *lab.Emitter) (lab.Result, error) {
	docs, tenants := p["docs"], p["tenants"]
	plain := make([]byte, p["doc_kb"]*1024)
	_, _ = rand.Read(plain)
	master := &kms{keys: [][]byte{newKey()}}
	total := docs * len(plain)

	// Ghi kho.
	boxes := make([][]byte, docs)
	keyOf := func(i int) int { return i } // tài liệu i dùng data key số mấy
	nKeys := docs
	if variant == "per-tenant" {
		keyOf, nKeys = func(i int) int { return i % tenants }, tenants
	}
	var deks []wrapped
	if variant == "direct" {
		for i := range boxes {
			if ctx.Err() != nil {
				return lab.Result{}, ctx.Err()
			}
			boxes[i] = seal(master.keys[0], plain, nil)
		}
	} else {
		raw := make([][]byte, nKeys)
		for i := range raw {
			raw[i] = newKey()
			box, v := master.wrap(raw[i])
			deks = append(deks, wrapped{box, v}) // chỉ lưu bản đã bọc
		}
		for i := range boxes {
			if ctx.Err() != nil {
				return lab.Result{}, ctx.Err()
			}
			boxes[i] = seal(raw[keyOf(i)], plain, nil)
		}
	}
	em.Logf("Kho: %d tài liệu, %.0f MB, %d data key", docs, float64(total)/(1<<20), len(deks))

	// Xoay khóa chính.
	master.keys = append(master.keys, newKey())
	master.calls = 0
	touched := 0
	start := time.Now()
	if variant == "direct" {
		for i := range boxes {
			if ctx.Err() != nil {
				return lab.Result{}, ctx.Err()
			}
			b, err := open(master.keys[0], boxes[i], nil)
			if err != nil {
				return lab.Result{}, err
			}
			boxes[i] = seal(master.keys[1], b, nil)
			touched += len(b)
		}
	} else {
		for i := range deks {
			dek, err := master.unwrap(deks[i].box, deks[i].version)
			if err != nil {
				return lab.Result{}, err
			}
			box, v := master.wrap(dek)
			deks[i] = wrapped{box, v}
			touched += len(dek)
		}
	}
	took := time.Since(start)
	master.keys[0] = nil // hủy khóa cũ: từ đây mọi thứ phải mở được bằng khóa mới

	bad := 0
	for i := range boxes {
		key := master.keys[1]
		if variant != "direct" {
			w := deks[keyOf(i)]
			k, err := master.unwrap(w.box, w.version)
			if err != nil {
				return lab.Result{}, err
			}
			key = k
		}
		if b, err := open(key, boxes[i], nil); err != nil || !bytes.Equal(b, plain) {
			bad++
		}
	}
	em.Logf("Hủy khóa cũ xong, đọc lại cả kho: %d tài liệu hỏng", bad)
	heavy := touched > total/100
	summary := fmt.Sprintf("Đúng: chỉ bọc lại %d data key, dữ liệu nằm yên.", len(deks))
	if heavy {
		summary = fmt.Sprintf("Sai: phải giải mã và mã hóa lại toàn bộ %.0f MB.", float64(touched)/(1<<20))
	}
	if bad > 0 {
		summary = fmt.Sprintf("Sai: %d tài liệu không đọc được nữa.", bad)
	}
	return lab.Result{OK: !heavy && bad == 0, Summary: summary, Metrics: []lab.Metric{
		{Key: "kb", Label: "Dữ liệu phải mã hóa lại", Value: float64(touched) / 1024, Unit: "KB", Bad: heavy},
		{Key: "ms", Label: "Thời gian xoay", Value: ms(took), Unit: "ms", Bad: heavy},
		{Key: "deks", Label: "Số data key", Value: float64(len(deks))},
		{Key: "blast", Label: "Lộ một khóa thì mất", Value: float64(docs) / float64(max(1, len(deks))), Unit: "tài liệu"},
	}}, nil
}

// ---------- bài 2 ----------

func runSwap(_ context.Context, variant string, _ map[string]int, em *lab.Emitter) (lab.Result, error) {
	key := newKey()
	aad := func(user string) []byte {
		if variant == "aad" {
			return []byte("accounts.balance|" + user) // bản mã này thuộc cột nào, dòng nào
		}
		return nil
	}
	db := map[string][]byte{
		"ty-phu": seal(key, []byte("9000000000"), aad("ty-phu")),
		"ke-xau": seal(key, []byte("50000"), aad("ke-xau")),
	}
	em.Logf("Kẻ xấu xem database: ke-xau = %x…, không đọc được gì", db["ke-xau"][:12])
	db["ke-xau"] = db["ty-phu"] // UPDATE accounts SET balance = (SELECT balance ...) WHERE id = 'ke-xau'
	em.Log("Kẻ xấu chép bản mã của ty-phu sang dòng của mình")

	got, err := open(key, db["ke-xau"], aad("ke-xau"))
	detected := err != nil
	owner, ownerErr := open(key, db["ty-phu"], aad("ty-phu"))
	if ownerErr != nil {
		return lab.Result{}, ownerErr
	}
	shown := 0.0
	if detected {
		em.Logf("Server giải mã số dư của ke-xau: lỗi %v", err)
	} else {
		em.Warnf("Server giải mã số dư của ke-xau: %s đồng, chữ ký hợp lệ", got)
		_, _ = fmt.Sscan(string(got), &shown)
	}
	em.Logf("Số dư của ty-phu vẫn đọc bình thường: %s", owner)
	summary := "Đúng: bản mã bị đặt nhầm chỗ, giải mã báo lỗi ngay."
	if !detected {
		summary = "Sai: kẻ xấu không biết khóa mà vẫn có 9 tỷ đồng."
	}
	return lab.Result{OK: detected, Summary: summary, Metrics: []lab.Metric{
		{Key: "detected", Label: "Phát hiện bị tráo", Value: b2f(detected), Bad: !detected},
		{Key: "balance", Label: "Số dư kẻ xấu có được", Value: shown, Unit: "đồng", Bad: !detected},
	}}, nil
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ---------- bài 3 ----------

func runNonce(_ context.Context, variant string, _ map[string]int, em *lab.Emitter) (lab.Result, error) {
	a := gcm(newKey())
	fixed := make([]byte, a.NonceSize()) // toàn số 0
	encrypt := func(plain string) []byte {
		nonce := fixed
		if variant == "random" {
			nonce = make([]byte, a.NonceSize())
			_, _ = rand.Read(nonce)
		}
		return a.Seal(nil, nonce, []byte(plain), nil)
	}
	mine := "Ghi chu cua ke xau, tu viet nen biet ro tung chu"
	secret := "So the: 4111 1111 1111 1111, PIN cua khach: 2580"
	c1, c2 := encrypt(mine), encrypt(secret)

	// Kẻ xấu chỉ có hai bản mã và nội dung ghi chú do chính mình viết. Không có khóa.
	n := min(len(mine), len(secret))
	guess := make([]byte, n)
	right := 0
	for i := range guess {
		guess[i] = c1[i] ^ c2[i] ^ mine[i]
		if guess[i] == secret[i] {
			right++
		}
	}
	em.Log("Kẻ xấu tính: bản mã 1 XOR bản mã 2 XOR nội dung mình biết")
	em.Logf("Ra: %q", guess)
	pct := 100 * float64(right) / float64(n)
	same := bytes.Equal(encrypt("dong y"), encrypt("dong y"))
	em.Logf("Mã hóa hai lần cùng một câu, bản mã giống hệt nhau: %v", same)
	good := pct < 50 && !same
	summary := "Đúng: kẻ xấu chỉ thu được rác."
	if !good {
		summary = fmt.Sprintf("Sai: đọc được %.0f%% nội dung bí mật mà không cần khóa.", pct)
	}
	return lab.Result{OK: good, Summary: summary, Metrics: []lab.Metric{
		{Key: "leaked", Label: "Nội dung bị lộ", Value: pct, Unit: "%", Bad: !good},
		{Key: "same", Label: "Cùng nội dung ra cùng bản mã", Value: b2f(same), Bad: same},
	}}, nil
}

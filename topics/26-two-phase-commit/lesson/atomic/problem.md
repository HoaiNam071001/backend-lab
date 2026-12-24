Chuyển 100 đồng từ ngân hàng A sang ngân hàng B. Hai database khác nhau, nên có **hai lần COMMIT**. Ở giữa hai lần đó là một khe hở.

```timeline
{
  "title": "Chết đúng vào khe hở",
  "lanes": ["Người điều phối", "Database A", "Database B"],
  "mem": {"A": 100, "B": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "trừ 100 ở A"},
    {"lane": 1, "kind": "ok", "text": "COMMIT", "set": {"A": 0}},
    {"lane": 0, "kind": "fail", "text": "chết"},
    {"lane": 2, "kind": "info", "text": "không ai gọi tới", "note": "B không biết là mình đang thiếu một lần cộng."}
  ],
  "end": {"ok": false, "text": "A mất 100, B không nhận được gì"}
}
```

Đổi thứ tự (cộng B trước) thì tiền được **đẻ ra** thay vì mất đi. Khe hở vẫn còn đó.

**Two-phase commit** (2PC, commit hai pha) đóng khe này bằng cách hỏi trước khi làm. Như chủ hôn trong đám cưới: hỏi chú rể "có đồng ý không", hỏi cô dâu "có đồng ý không", cả hai nói có thì mới tuyên bố. Đã nói "có" rồi thì không được rút lại.

Trong bài, một Postgres đóng vai cả hai database: mỗi bên có connection và transaction riêng, không ai thấy ai.

App có lỗi: key được viết cứng, hoặc lưu lại từ lần thanh toán trước. Khách trả 10, rồi lần sau trả 500, và cả hai lần gửi **cùng một key**.

```timeline
{
  "title": "Key cũ, nội dung mới",
  "lanes": ["App", "Server"],
  "mem": {"đã trả thật": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "key K, trả 10"},
    {"lane": 1, "kind": "ok", "text": "trừ 10, nhớ K", "set": {"đã trả thật": 10}},
    {"lane": 0, "kind": "send", "text": "key K, trả 500"},
    {"lane": 1, "kind": "info", "text": "K quen → trả lời cũ", "note": "Server tưởng đây là lần gọi lại của khoản 10."},
    {"lane": 0, "kind": "fail", "text": "nhận 200 OK, giao hàng", "note": "App hiểu là đã trả 500."}
  ],
  "end": {"ok": false, "text": "Thiếu 500, và không có lỗi nào trong log"}
}
```

Lần này không phải trừ thừa, mà là **trừ thiếu trong im lặng**.

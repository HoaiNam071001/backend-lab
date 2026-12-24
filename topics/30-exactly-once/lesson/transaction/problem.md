Nhưng Kafka có quảng cáo "exactly-once semantics". Vậy là sao?

Kafka có **transaction**. Nó gộp được hai thứ: các message **ghi ra** topic khác, và **vị trí đã đọc**. Cả hai cùng có hiệu lực hoặc cùng không.

Để ý kỹ: cả hai đều nằm **trong Kafka**. Bài này đọc topic A, ghi ra topic B, và gửi email cho khách:

```timeline
{
  "title": "Transaction không với tới hộp thư của khách",
  "lanes": ["Consumer", "Topic B", "Dịch vụ email"],
  "steps": [
    {"lane": 0, "kind": "info", "text": "bắt đầu transaction"},
    {"lane": 1, "kind": "write", "text": "message 1 (chưa ai thấy)"},
    {"lane": 2, "kind": "send", "text": "gửi email"},
    {"lane": 0, "kind": "fail", "text": "chết, transaction bị hủy"},
    {"lane": 1, "kind": "ok", "text": "message 1 bị bỏ, như chưa từng có"},
    {"lane": 2, "kind": "fail", "text": "email đã vào hộp thư của khách"},
    {"lane": 0, "kind": "retry", "text": "làm lại: gửi email lần nữa"}
  ],
  "end": {"ok": false, "text": "Kafka sạch sẽ, khách nhận hai email"}
}
```

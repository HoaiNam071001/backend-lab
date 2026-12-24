Kafka, SQS, RabbitMQ đều hứa giao mỗi message **ít nhất một lần**. Nghĩa là: có lúc hai lần. Không phải lỗi, mà là lựa chọn của họ: thà trùng còn hơn mất.

Trùng theo hai kiểu, và kiểu thứ hai khó hơn hẳn:

```timeline
{
  "title": "Hai consumer cùng cầm một message",
  "lanes": ["Consumer cũ", "Hàng đợi", "Consumer mới"],
  "mem": {"ví": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "nhận: nạp 10"},
    {"lane": 0, "kind": "wait", "text": "chậm, quên báo là còn sống"},
    {"lane": 1, "kind": "info", "text": "tưởng nó chết, giao cho người khác"},
    {"lane": 2, "kind": "read", "text": "nhận: nạp 10"},
    {"lane": 0, "kind": "write", "text": "+10", "set": {"ví": 10}},
    {"lane": 2, "kind": "write", "text": "+10", "set": {"ví": 20}}
  ],
  "end": {"ok": false, "text": "Nạp 10 thành 20"}
}
```

Bài này có 90 message, được giao **150 lần**: 30 cái trùng cách nhau, 30 cái trùng **cùng một lúc**.

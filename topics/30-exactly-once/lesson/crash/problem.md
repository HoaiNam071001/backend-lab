Consumer làm hai việc với mỗi message: **cộng tiền**, và **lưu vị trí** đã đọc tới đâu. Hai việc thì phải có việc trước việc sau, và server có thể chết ở giữa.

```timeline
{
  "title": "Chết ở giữa thì kiểu nào cũng dở",
  "lanes": ["Consumer", "Ví", "Vị trí trên Kafka"],
  "mem": {"ví": 0, "vị trí": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "đọc message 1"},
    {"lane": 1, "kind": "write", "text": "+10", "set": {"ví": 10}},
    {"lane": 0, "kind": "fail", "text": "chết"},
    {"lane": 0, "kind": "info", "text": "bật lại, vị trí vẫn là 0"},
    {"lane": 0, "kind": "read", "text": "đọc lại message 1"},
    {"lane": 1, "kind": "write", "text": "+10", "set": {"ví": 20}}
  ],
  "end": {"ok": false, "text": "Đổi thứ tự hai việc thì thành mất tiền"}
}
```

Người ta hay hỏi "làm sao giao **đúng một lần**?". Câu trả lời thật: không giao đúng một lần được. Chỉ làm cho **tác dụng** đúng một lần được.

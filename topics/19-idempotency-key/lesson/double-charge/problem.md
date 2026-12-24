Khách bấm **Thanh toán**. Mạng chậm, màn hình quay mãi, khách bấm lại. Cùng lúc đó app cũng tự gọi lại vì hết timeout. Server nhận nhiều request giống hệt nhau.

Điều khó là client **không thể biết** lần đầu đã thành công hay chưa:

```timeline
{
  "title": "Mất câu trả lời, không phải mất yêu cầu",
  "lanes": ["App", "Server"],
  "mem": {"đã trừ": "0 đồng"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "trả 100"},
    {"lane": 1, "kind": "write", "text": "trừ tiền", "set": {"đã trừ": "100 đồng"}},
    {"lane": 1, "kind": "fail", "text": "trả lời … mạng đứt"},
    {"lane": 0, "kind": "wait", "text": "chờ … timeout", "note": "App chỉ biết là không có câu trả lời. Chưa trừ, hay trừ rồi mà mất tin?"},
    {"lane": 0, "kind": "retry", "text": "trả 100 (gọi lại)"},
    {"lane": 1, "kind": "write", "text": "trừ tiền lần nữa", "set": {"đã trừ": "200 đồng"}}
  ],
  "end": {"ok": false, "text": "Khách mất tiền hai lần"}
}
```

**Idempotency key** giải quyết việc này: client tạo một mã cho mỗi **ý định** của người dùng ("trả tiền đơn 42") và gửi kèm trong mọi lần gọi lại. Server thấy mã quen thì trả lại câu trả lời cũ, không làm lại.

Như gọi món có số bàn: gọi "bàn 5, một phở" hai lần, bếp vẫn chỉ nấu một tô.

*Idempotent* nghĩa là: làm một lần hay nhiều lần, kết quả như nhau.

Access token ngắn hạn thì an toàn rồi. Nhưng **refresh token** sống tới 30 ngày, và ai có nó thì lấy được access token mới mãi.

```timeline
{
  "title": "Kẻ trộm kiên nhẫn",
  "lanes": ["Chủ tài khoản", "Server", "Kẻ trộm"],
  "steps": [
    {"lane": 2, "kind": "info", "text": "chép được refresh token"},
    {"lane": 2, "kind": "send", "text": "làm mới"},
    {"lane": 1, "kind": "ok", "text": "đây, token mới"},
    {"lane": 0, "kind": "send", "text": "làm mới"},
    {"lane": 1, "kind": "ok", "text": "đây, token mới"},
    {"lane": 2, "kind": "send", "text": "làm mới, làm mới, làm mới..."}
  ],
  "end": {"ok": false, "text": "Không ai biết có hai người đang dùng"}
}
```

Khó ở chỗ chủ tài khoản **không hay biết gì**, nên không ai đi bấm thu hồi cả. Server phải tự nhận ra.

Bài này mô phỏng 30 ngày. Kẻ trộm chép được token ngay đầu tiên và làm mới mỗi giờ. Chủ tài khoản mở app 8 giờ một lần.

Tự động chuyển máy nghe rất hay. Nhưng chuyển **khi nào**? Mỗi lần chuyển là một đợt lỗi ngắn: kết nối đứt, request dở dang hỏng, cache nguội.

```timeline
{
  "title": "Giật mình vì một tiếng động",
  "lanes": ["Người canh", "Máy chính"],
  "steps": [
    {"lane": 0, "kind": "send", "text": "còn sống không?"},
    {"lane": 1, "kind": "ok", "text": "còn"},
    {"lane": 0, "kind": "send", "text": "còn sống không?"},
    {"lane": 1, "kind": "info", "text": "còn (gói tin bị rớt)"},
    {"lane": 0, "kind": "fail", "text": "không trả lời! Chuyển máy!", "note": "Máy chính vẫn khỏe mạnh."}
  ],
  "end": {"ok": false, "text": "Tự gây ra sự cố mà mình định phòng"}
}
```

Bài này mô phỏng 24 giờ, mỗi giây kiểm tra một lần, mạng rớt **2%** số lần. Tới giờ thứ 23 thì máy chính chết thật.

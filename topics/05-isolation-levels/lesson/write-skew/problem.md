Luật của bệnh viện: lúc nào cũng có **ít nhất một** bác sĩ trực. Alice và Bob đang cùng trực. Cả hai cùng mệt và cùng bấm "xin nghỉ":

```timeline
{
  "title": "Hai người sửa hai dòng khác nhau",
  "lanes": ["Alice", "Database", "Bob"],
  "mem": {"đang trực": 2},
  "steps": [
    {"lane": 0, "kind": "read", "text": "có 2 người trực, mình nghỉ được"},
    {"lane": 2, "kind": "read", "text": "có 2 người trực, mình nghỉ được"},
    {"lane": 0, "kind": "write", "text": "Alice nghỉ, COMMIT", "set": {"đang trực": 1}},
    {"lane": 2, "kind": "write", "text": "Bob nghỉ, COMMIT", "set": {"đang trực": 0}, "note": "Hai dòng khác nhau. Không ai đè lên ai, nên không có gì để phát hiện."}
  ],
  "end": {"ok": false, "text": "Không còn ai trực"}
}
```

Khác với bài trước: ở đây **không ai ghi đè ai**. Từng người làm đúng luật, cộng lại thì phá luật. Lỗi này tên là **write skew**.

Bạn gặp nó mỗi khi có câu kiểu "đếm xem còn không, rồi mới làm": đặt phòng họp, giới hạn số thiết bị đăng nhập, tổng chi không vượt ngân sách.

Giả sử thứ tự đã đúng: ghi database, rồi xóa cache. Còn một câu hỏi: **lệnh xóa bị lỗi thì sao?**

```timeline
{
  "title": "Không ai nhớ là phải xóa",
  "lanes": ["Ứng dụng", "Database", "Cache"],
  "mem": {"database": "100k", "cache": "100k"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "UPDATE giá", "set": {"database": "80k"}},
    {"lane": 0, "kind": "send", "text": "DEL trên Redis"},
    {"lane": 0, "kind": "fail", "text": "mạng lỗi, hoặc server chết đúng lúc này"},
    {"lane": 2, "kind": "info", "text": "vẫn 100k", "note": "Database đã COMMIT, không rollback được. Cache thì không hay biết gì."}
  ],
  "end": {"ok": false, "text": "Giá sai tới lần sửa tiếp theo, có thể là sang năm"}
}
```

Đây lại là chuyện ghi vào hai nơi, giống outbox ở chủ đề 23. Bài này mô phỏng một ngày với 1.000 sản phẩm, 2.000 lần sửa giá, và 20 lệnh xóa bị mất.

```json
{"id": 1, "amount": 5000000, "total": {"value": 5000000, "currency": "VND"}}
```

👉 Cả 200 người đều đúng. App cũ đọc `amount` và bỏ qua `total` vì không biết nó là gì. App mới làm ngược lại.

**Thêm thì an toàn, bớt và đổi thì không.** Đây là cách nên nghĩ tới đầu tiên, và nó chính là "mở rộng rồi thu gọn" ở chủ đề 10, áp dụng cho API.

Giá phải trả: câu trả lời phình dần, và `amount` phải còn đó tới khi không ai dùng. Muốn biết còn ai dùng không thì **đo**: ghi lại phiên bản app theo từng request.

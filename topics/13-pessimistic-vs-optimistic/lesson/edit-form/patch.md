```go
// client chỉ gửi trường đã đổi: {"body": "nội dung mới"}
pool.Exec(ctx, "UPDATE articles SET body = $1 WHERE id = 1", body)
```

**Ý tưởng:** Lan và Minh sửa hai chỗ khác nhau, vốn không hề xung đột. Chỉ ghi đúng cột đã sửa thì không ai đè ai.

| Ưu | Nhược |
|---|---|
| Đơn giản, không cần xử lý xung đột | Hai người sửa **cùng một trường** thì vẫn đè nhau |
| | Các trường phụ thuộc nhau có thể thành tổ hợp vô lý, ví dụ ngày bắt đầu sau ngày kết thúc |

**Kết hợp cả hai là tốt nhất:** chỉ gửi trường đã đổi, kèm `version` để phát hiện khi đụng cùng trường.

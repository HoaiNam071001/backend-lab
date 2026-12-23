```go
// form gửi lên đủ mọi trường, kể cả trường người dùng không đụng tới
pool.Exec(ctx, "UPDATE articles SET title = $1, body = $2 WHERE id = 1", form.Title, form.Body)
```

👉 Bấm **Chạy**: tiêu đề của Lan mất, không có lỗi nào.

Đây là hành vi mặc định của hầu hết API kiểu `PUT` lưu cả đối tượng, và của ORM khi gọi `Save()`.

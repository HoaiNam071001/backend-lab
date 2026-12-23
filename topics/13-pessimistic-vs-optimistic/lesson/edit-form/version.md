```go
tag, _ := pool.Exec(ctx, `
    UPDATE articles SET title = $1, body = $2, version = version + 1
    WHERE id = 1 AND version = $3`, form.Title, form.Body, form.Version)
if tag.RowsAffected() == 0 {
    return http.StatusConflict   // 409: "Bài đã được người khác sửa"
}
```

**Ý tưởng:** form mang theo số `version` lúc mở. Lúc lưu mà version đã khác thì từ chối, thay vì đè lên.

Trong thí nghiệm, Minh nhận 409, tải bản mới và áp lại phần của mình. Ngoài đời, giao diện nên hiện hai bản cạnh nhau để người dùng quyết định, đừng làm mất những gì họ đã gõ.

| Ưu | Nhược |
|---|---|
| Không ai phải chờ, không mất dữ liệu âm thầm | Phải làm thêm màn hình xử lý xung đột |
| Hoạt động qua nhiều request, nhiều server | |

HTTP có sẵn cơ chế này: server trả `ETag`, client gửi lại `If-Match`, không khớp thì trả `412 Precondition Failed`.

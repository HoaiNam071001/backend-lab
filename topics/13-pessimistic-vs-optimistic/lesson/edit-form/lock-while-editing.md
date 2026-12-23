```go
tx.QueryRow(ctx, "SELECT ... FOR UPDATE")   // lúc mở form
// người dùng ngồi gõ ...
tx.Exec(ctx, "UPDATE ...")                  // lúc bấm Lưu
tx.Commit(ctx)
```

Không mất dữ liệu, nhưng 👉 bấm **Chạy**: Minh phải chờ gần hết thời gian Lan ngồi sửa mới mở được form.

Ngoài đời còn tệ hơn: Lan đi ăn trưa thì cả bài viết bị khóa đến chiều. Mỗi người đang sửa chiếm một connection, 50 người là cạn pool. Với web, request mở form và request lưu là hai request khác nhau, nên giữ transaction qua cả hai gần như không làm được.

**Quy tắc:** không bao giờ giữ transaction trong lúc chờ con người.

```go
for attempt := 0; attempt < 5; attempt++ {
    err := transfer(ctx, from, to)
    var pe *pgconn.PgError
    if errors.As(err, &pe) && pe.Code == "40P01" {
        time.Sleep(khoảngNgẫuNhiên)   // lệch nhịp để không đụng lại
        continue                       // chạy lại CẢ transaction
    }
    return err
}
```

**Ý tưởng:** Postgres đã hoàn tác giao dịch bị hủy, nên chạy lại từ đầu là an toàn.

Lần đo mẫu: mọi giao dịch thành công, **nhưng** mỗi cặp vẫn mất hơn 1 giây. Deadlock vẫn xảy ra đủ, chỉ là người dùng không thấy lỗi.

| Ưu | Nhược |
|---|---|
| Xử lý được cả những deadlock không lường trước | Mỗi lần vẫn trả giá 1 giây |
| Dùng chung cho lỗi 40001 của SERIALIZABLE (chủ đề 05) | Việc trong transaction bị làm lại, nên không được gửi mail hay gọi API ở trong đó |

**Dùng khi:** làm lưới an toàn, **bên cạnh** việc khóa đúng thứ tự, không phải để thay thế.

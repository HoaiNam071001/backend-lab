```go
tx, _ := pool.Begin(ctx)          // mượn connection
defer tx.Rollback(ctx)
tx.QueryRow(ctx, "SELECT email FROM users ...")
callPaymentAPI(ctx)               // 100 ms, connection nằm không
tx.Exec(ctx, "INSERT INTO orders ...")
tx.Commit(ctx)                    // tới đây mới trả
```

**Tính nhẩm giới hạn của hệ thống:**

> Số request mỗi giây tối đa = số connection ÷ thời gian giữ mỗi connection

Ở đây là 5 ÷ 0,1 giây = **50 request/giây**. 60 request đến cùng lúc cần khoảng 1,2 giây, vượt quá timeout 500 ms.

👉 Bấm **Chạy**. Lần đo mẫu: 20 request thành công, **40 request thất bại**. Những request thất bại chưa kịp gửi câu SQL nào.

Transaction mở lâu còn gây hại cho DB: dòng đã sửa bị khóa suốt thời gian đó, và vacuum không dọn được dữ liệu cũ (chủ đề 07).

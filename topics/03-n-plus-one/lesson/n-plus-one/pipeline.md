```go
var b pgx.Batch
for _, o := range orders {
    b.Queue("SELECT name FROM items WHERE order_id = $1", o.ID)
}
res := pool.SendBatch(ctx, &b)   // gửi 100 query trong một lượt
defer res.Close()
```

**Ý tưởng:** vẫn 101 query, nhưng gửi chung một chuyến, nên chỉ **2 lượt đi về**. Lần đo mẫu khoảng 4 ms.

Nó chứng minh một điều: thủ phạm chính của N+1 là **số lượt qua mạng**, không phải số query.

| Ưu | Nhược |
|---|---|
| Giữ nguyên từng câu SQL cũ | DB vẫn phải chạy 100 câu |
| Gộp được cả những query khác loại | Phải đọc kết quả đúng thứ tự đã gửi |

**Dùng khi:** cần gửi nhiều câu **khác nhau** cùng lúc, hoặc ghi nhiều dòng. Nếu các câu giống nhau thì `ANY` gọn hơn.

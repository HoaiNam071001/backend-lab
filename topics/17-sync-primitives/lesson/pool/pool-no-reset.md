```go
buf := pool.Get().(*bytes.Buffer)
defer pool.Put(buf)
render(buf, user)            // ghi tiếp vào sau dữ liệu của người trước
```

👉 Bấm **Chạy**. Rất nhanh, gần như không cấp phát. Và **gần như mọi** câu trả lời chứa dữ liệu của người khác.

Lỗi này lọt qua test đơn vị: test chạy một request, buffer lúc đó còn mới. Chỉ khi có người dùng thứ hai mới lộ.

Người viết tài liệu của `sync.Pool` không hứa đồ lấy ra là sạch. Đồ trong giỏ còn có thể **biến mất bất cứ lúc nào** khi GC chạy, nên cũng không được dùng nó để cất dữ liệu.

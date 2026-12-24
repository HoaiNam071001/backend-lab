```go
tx.Exec(ctx, "UPDATE shops SET orders = orders + 1 WHERE id = 1")   // khóa ngay
for _, step := range steps { ... }                                   // 15 ms, vẫn giữ khóa
tx.Commit(ctx)
```

👉 Bấm **Chạy**. Lần đo mẫu: 100 đơn mất **1.815 ms**, 55 đơn/giây.

Rất dễ viết ra thứ tự này, vì nghe hợp lý: "cập nhật shop trước, rồi xử lý chi tiết". Code review cũng hiếm khi để ý, vì kết quả luôn đúng.

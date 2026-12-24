```go
func Pay(ctx, amount) { 
    db.Exec("INSERT INTO payments (amount) VALUES ($1)", amount)
}
```

👉 Bấm **Chạy**. 5 request, trừ tiền **5 lần**.

Khóa nút sau khi bấm có giúp không? Có, nên làm, nhưng không đủ. App vẫn tự gọi lại, load balancer có thể gọi lại, người dùng tải lại trang. **Chặn ở giao diện là để tiện, chặn ở server mới là đúng.**

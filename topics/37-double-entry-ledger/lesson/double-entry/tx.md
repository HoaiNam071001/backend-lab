```go
pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
    // hai câu UPDATE, cùng thành công hoặc cùng không
})
```

👉 Còn mất **14.000 đồng**. Transaction đã chặn được chuyện server chết: dở dang thì tự hủy.

Nhưng nó không biết gì về **ý nghĩa** của tiền. Trừ 10.000 bên này, cộng 9.000 bên kia, với database đó là hai câu UPDATE hoàn toàn hợp lệ.

Tệ hơn nữa: bạn biết thiếu 14.000, nhưng **không biết ở lần chuyển nào**. Phải dừng hệ thống và ngồi đối chiếu log.

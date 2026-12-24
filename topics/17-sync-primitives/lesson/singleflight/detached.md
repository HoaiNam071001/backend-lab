```go
ch := group.DoChan("product:"+id, func() (any, error) {
    qctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
    defer cancel()
    return db.Query(qctx, id)         // không phụ thuộc ai đứng đầu
})
select {
case r := <-ch:
    return r.Val, r.Err
case <-ctx.Done():                    // ai bỏ đi thì chỉ người đó thôi chờ
    return nil, ctx.Err()
}
```

Hai thay đổi:

1. **`WithoutCancel`**: việc chung không chết theo người đầu tiên. Đi kèm timeout riêng để không treo mãi.
2. **`DoChan` + `select`**: mỗi người chờ theo `ctx` của chính mình.

👉 Lần đo mẫu: **1 query, 0 người bị lỗi**.

| Ưu | Nhược |
|---|---|
| DB chỉ làm một lần | Query lỗi thì cả nhóm cùng nhận lỗi |
| Không cần thêm hạ tầng | Chỉ gộp trong **một** instance: 10 instance là 10 query |

10 query thay vì 1.000 thường là đủ tốt. Gộp trên toàn hệ thống thì xem chủ đề 31.

```go
pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
    tx.Exec(ctx, "INSERT INTO likes (post_id) VALUES (1)")
    tx.Exec(ctx, "UPDATE counters SET n = n + 1 WHERE post_id = 1")   // khóa từ đây
    writeNotification()                                               // 5 ms, vẫn giữ khóa
    return nil                                                        // COMMIT mới nhả
})
```

👉 Bấm **Chạy**. Lần đo mẫu: 300 like mất **1.806 ms**, chỉ 166 like/giây, dù có 20 người bấm song song.

Thử tăng **Số người bấm cùng lúc** từ 20 lên 50: thời gian gần như không đổi. Đó là dấu hiệu chắc chắn của một điểm nghẽn: **thêm tài nguyên mà không nhanh hơn**.

Hậu quả lan rộng hơn nút like: mỗi người chờ đang giữ một connection. Pool cạn, và các trang không liên quan cũng treo (chủ đề 01).

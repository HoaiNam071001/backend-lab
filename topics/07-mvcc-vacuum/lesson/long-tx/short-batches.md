```go
last := 0
for {
    // mỗi câu là một transaction riêng, xong là nhả ngay
    rows := pool.Query(ctx, "SELECT ... WHERE id > $1 ORDER BY id LIMIT 500", last)
    ...
    process(rows)        // không giữ transaction nào trong lúc này
}
```

**Ý tưởng:** cắt báo cáo thành nhiều phần ngắn. Giữa hai phần không ai giữ snapshot, VACUUM có cơ hội dọn.

👉 Lần đo mẫu: **0 dead tuple** còn lại, bảng chỉ gấp 2 đến 3 lần.

| Ưu | Nhược |
|---|---|
| VACUUM dọn được | Các phần đọc ở thời điểm khác nhau, số tổng có thể lệch |
| Lỗi giữa chừng thì chạy tiếp từ `last` | Code dài hơn |

Báo cáo cần con số chính xác tại **một** thời điểm thì chạy nó trên **read replica**, hoặc trên bảng tổng hợp sẵn.

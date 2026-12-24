```go
for {
    // trong một transaction
    tx.Exec(ctx, "SET LOCAL lock_timeout = '50ms'")
    _, err := tx.Exec(ctx, "ALTER TABLE users ADD COLUMN phone text")
    if code(err) != "55P03" { return err }      // 55P03: không lấy được khóa
    time.Sleep(200 * time.Millisecond)          // rút lui cho người khác đi, rồi thử lại
}
```

**Ý tưởng:** xin khóa, nhưng chỉ chờ một chút. Không được thì **rời khỏi hàng** cho mọi người đi, lát sau quay lại.

👉 Lần đo mẫu: thử 7 lần, mất tổng cộng 1.563 ms. Nhưng người dùng chỉ khựng nhiều nhất **65 ms**, và ứng dụng làm được **6.341 request** thay vì 113.

| Ưu | Nhược |
|---|---|
| Người dùng gần như không thấy gì | Có thể thử mãi không được nếu bảng luôn có query dài |
| Áp dụng cho mọi loại DDL | Phải viết vòng lặp, hoặc dùng công cụ có sẵn |

Nên đặt giới hạn số lần thử. Hết lượt thì dừng và báo người trực, đừng thử vô hạn.

```go
pool.QueryRow(ctx, "SELECT stock FROM products WHERE id = $1", id).Scan(&stock)
if stock <= 0 { return ErrSoldOut }
// ... tính giá, kiểm tra mã giảm giá ...
pool.Exec(ctx, "UPDATE products SET stock = $2 WHERE id = $1", id, stock-1)
```

👉 Bấm **Chạy**. Lần đo mẫu: bán **400 đơn** nhưng kho chỉ trừ **22**. 378 đơn không có hàng để giao.

Bọc trong `BEGIN ... COMMIT` **không** sửa được. Ở mức mặc định `READ COMMITTED`, transaction không ngăn người khác sửa dòng bạn vừa đọc (chủ đề 05).

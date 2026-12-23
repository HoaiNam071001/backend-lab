```go
pool.QueryRow(ctx, "SELECT sum(price) FROM items").Scan(&items)
pool.QueryRow(ctx, "SELECT sum(amount) FROM payments").Scan(&paid)
```

**Ý tưởng:** mỗi bảng con một query riêng, giống cách `= ANY($1)` ở bài trước. Không JOIN thì không có gì để nhân.

| Ưu | Nhược |
|---|---|
| Dễ đọc, khó sai | Thêm một lượt đi về |
| | Hai query chạy ở hai thời điểm, dữ liệu có thể đổi ở giữa |

Nếu hai con số phải khớp nhau tuyệt đối, chạy cả hai trong một transaction `REPEATABLE READ` để cùng nhìn một thời điểm (chủ đề 05).

**Dùng khi:** hiển thị trang chi tiết, danh sách. Đây là lựa chọn an toàn nhất khi có nhiều bảng con.

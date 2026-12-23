```go
tag, _ := pool.Exec(ctx,
    "UPDATE products SET stock = stock - 1 WHERE id = $1 AND stock > 0", id)
if tag.RowsAffected() == 0 {
    return ErrSoldOut
}
```

**Ý tưởng:** đừng đọc về rồi tính. Nhờ DB **tự tính** và tự kiểm tra trong một câu lệnh. Khóa dòng chỉ tồn tại trong chớp mắt.

Lần đo mẫu: **92 ms**, nhanh hơn hai cách kia khoảng 13 lần khi tranh nhau cao.

| Ưu | Nhược |
|---|---|
| Nhanh nhất, ngắn nhất, không vòng lặp | Chỉ dùng được khi logic viết gọn được trong SQL |

Thêm một lớp bảo vệ cuối cùng trong DB, để code có lỗi thì cũng không bán âm:

```sql
ALTER TABLE products ADD CHECK (stock >= 0);
```

**Luôn thử cách này trước.** Chỉ dùng hai cách kia khi phần xử lý ở giữa không viết được bằng SQL.

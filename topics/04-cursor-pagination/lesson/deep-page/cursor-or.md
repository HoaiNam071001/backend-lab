Bạn đã chuyển sang cursor, nhưng viết điều kiện theo cách nghĩ thông thường:

```sql
WHERE created_at < $1
   OR (created_at = $1 AND id < $2)
```

Kết quả trả về **đúng**. Nhưng nhìn kế hoạch:

```
->  Index Only Scan using posts_feed on posts
      Filter: ((created_at < ...) OR (created_at = ... AND id < ...))
      Rows Removed by Filter: 270000
```

Điều kiện nằm ở **Filter**, không phải **Index Cond**. Khác nhau rất lớn:

- **Index Cond**: dùng điều kiện để nhảy thẳng tới chỗ cần.
- **Filter**: đọc từng mục rồi mới kiểm tra, không khớp thì bỏ.

Postgres không suy ra được `OR` này là một điểm liên tục trong index, nên đọc từ đầu, y hệt `OFFSET`. Lần đo mẫu: cũng **1.038 trang**.

**Bài học:** đổi sang cursor chưa đủ. Phải xem `EXPLAIN` để chắc nó nằm ở `Index Cond`.

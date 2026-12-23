```sql
CREATE INDEX ON orders (created_at, user_id);
```

Index xếp theo thời gian trước, nên đơn của user 42 **nằm rải rác** khắp index:

```
01/03  user 7
01/03  user 42   <- lấy
02/03  user 15
02/03  user 88
...
```

Postgres đi ngược từ đơn mới nhất, gặp user 42 thì lấy, đủ 20 thì dừng. Mỗi user chiếm phần rất nhỏ nên phải đi qua khoảng 40.000 mục mới đủ.

**Cái bẫy khi đọc EXPLAIN:** kế hoạch ghi `Index Scan` và `Index Cond: (user_id = 42)`, trông y hệt bản đúng, cũng không có dòng "Rows Removed". Chỉ có **Buffers** tố cáo: 189 trang so với 23. Vì vậy luôn thêm `BUFFERS`.

Càng tệ hơn với user đã lâu không mua: phải đi hết cả index mà vẫn không đủ 20 đơn.

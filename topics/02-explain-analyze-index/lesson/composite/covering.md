```sql
CREATE INDEX ON orders (user_id, created_at) INCLUDE (total);
```

**Ý tưởng:** bản trước đọc 20 trang bảng chỉ để lấy `total`. Nhét luôn `total` vào index thì không cần mở bảng nữa. Kế hoạch thành `Index Only Scan`, lần đo mẫu còn **4 trang**.

`INCLUDE` nghĩa là "mang theo thôi", không dùng để tìm hay sắp xếp.

Nhìn dòng `Heap Fetches: 0`. Nếu số này lớn, Postgres vẫn phải mở bảng để kiểm tra dòng còn sống hay không, thường vì bảng vừa bị sửa nhiều mà chưa vacuum (chủ đề 07).

| Ưu | Nhược |
|---|---|
| Ít trang nhất, rất có lợi khi dữ liệu không nằm sẵn trong bộ nhớ | Index to hơn |
| | Mỗi lần sửa `total` phải sửa cả index |

**Dùng khi:** query chạy rất thường xuyên và chỉ cần thêm một hai cột nhỏ. Đừng nhét cả bảng vào.

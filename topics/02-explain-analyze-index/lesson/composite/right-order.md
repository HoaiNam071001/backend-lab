```sql
CREATE INDEX ON orders (user_id, created_at);
```

Giờ các đơn của user 42 nằm **liền nhau**, và bên trong đã **xếp sẵn theo thời gian**:

```
user 41  30/12
user 42  02/01
user 42  05/01
...
user 42  28/12   <- nhảy thẳng tới đây, đi ngược 20 mục là xong
user 43  01/01
```

Một index giải quyết cả hai việc: **lọc** theo user và **sắp xếp** theo thời gian. Kế hoạch không còn bước `Sort`.

Lần đo mẫu: **23 trang**: 3 trang đi xuống cây index, và 20 trang bảng để lấy cột `total` của 20 đơn.

**Quy tắc xếp cột:**

1. Cột so sánh **bằng** (`=`) đứng trước.
2. Cột **sắp xếp** hoặc so sánh khoảng (`>`, `<`, `BETWEEN`) đứng sau.

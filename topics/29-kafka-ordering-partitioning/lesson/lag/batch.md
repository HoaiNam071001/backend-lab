Giữ 3 partition, 3 consumer. Nhưng đọc 100 message một lần và ghi database **một câu**:

```sql
INSERT INTO ... SELECT * FROM unnest($1::int[], $2::text[]);
```

👉 Tồn **0**, sức xử lý **12.000** mỗi giây, gấp **20 lần** mà không thêm máy nào.

5 ms kia phần lớn là chờ mạng. Đi chợ 100 món thì đi một chuyến, đừng đi 100 chuyến. Nên thử cách này **trước** khi thêm partition.

Không ép gì cả. Planner ước lượng 99% dòng khớp nên chọn đọc tuần tự:

```
Aggregate
  ->  Seq Scan on orders
        Filter: (status = 'done')
        Rows Removed by Filter: 2000
```

Mỗi trang đọc đúng **một lần**, theo thứ tự: 3.637 trang.

**Khi nào planner chọn sai?** Hầu hết là do thống kê cũ. Dấu hiệu là số dòng ước lượng (`rows=` ở phần cost) lệch xa số dòng thật (`actual rows=`). Cách sửa đầu tiên luôn là:

```sql
ANALYZE orders;
```

Rất hay gặp ngay sau khi import một lượng lớn dữ liệu, trước khi autovacuum kịp chạy.

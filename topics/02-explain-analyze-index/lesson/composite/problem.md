Bảng `orders` có 200.000 đơn, mỗi user 100 đơn. Trang "Đơn hàng của tôi" cần 20 đơn mới nhất:

```sql
SELECT created_at, total FROM orders
WHERE user_id = 42
ORDER BY created_at DESC LIMIT 20;
```

**Index** giống mục lục cuối sách: thay vì lật cả cuốn, bạn tra mục lục rồi mở đúng trang. Với index nhiều cột, **thứ tự cột** quyết định mục lục đó có dùng được hay không.

Hãy nghĩ tới danh bạ xếp theo **(họ, tên)**. Tìm mọi người họ Nguyễn: rất nhanh, họ nằm liền nhau. Tìm mọi người tên Nam: phải đọc cả cuốn, vì tên Nam rải ở mọi họ.

### Cách xem DB đang làm gì

Đặt `EXPLAIN (ANALYZE, BUFFERS)` trước câu query. Postgres chạy thật rồi kể lại:

```
Limit (actual time=0.044..0.071 rows=20 loops=1)
  Buffers: shared hit=20 read=3
  ->  Index Scan Backward using orders_idx on orders (rows=20 loops=1)
        Index Cond: (user_id = 42)
```

Đọc **từ trong ra ngoài** (dòng thụt vào sâu nhất chạy trước), và nhìn ba thứ:

1. **Kiểu đọc**: `Seq Scan` là đọc cả bảng, `Index Scan` là tra index rồi mở bảng, `Index Only Scan` là chỉ đọc index.
2. **Buffers**: số trang 8 KB đã đọc (`hit` có sẵn trong bộ nhớ, `read` phải lấy từ ngoài). Đây là thước đo tốt nhất vì không phụ thuộc máy nhanh hay chậm.
3. **Rows Removed by Filter**: số dòng đọc lên rồi vứt đi. Số này lớn nghĩa là thiếu index phù hợp.

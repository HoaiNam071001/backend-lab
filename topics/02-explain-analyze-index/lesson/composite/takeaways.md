### Cần nhớ

- Cột `=` trước, cột sắp xếp hoặc khoảng sau.
- Index `(a, b)` dùng được cho query lọc theo `a`, hoặc `a` và `b`. Chỉ lọc theo `b` thì gần như vô ích. Vì vậy đã có `(a, b)` thì không cần index riêng `(a)`.
- Đánh giá query bằng **Buffers**, không bằng thời gian.
- Trên bảng đang chạy thật, tạo index bằng `CREATE INDEX CONCURRENTLY` để không chặn ghi (chủ đề 10).

### Có index mà không được dùng: bọc hàm quanh cột

```sql
-- Không dùng được index trên created_at
WHERE date_trunc('day', created_at) = '2026-03-01'
-- Dùng được
WHERE created_at >= '2026-03-01' AND created_at < '2026-03-02'

-- Không dùng được index trên email
WHERE lower(email) = 'a@b.com'
-- Sửa: tạo index trên chính biểu thức
CREATE INDEX ON users (lower(email));
```

Tương tự, `LIKE '%abc'` không dùng được index thường vì không biết chữ bắt đầu bằng gì.

### Câu hỏi phỏng vấn hay gặp

- Query `WHERE a = ? AND b > ? ORDER BY b` thì index thế nào?
- Vì sao không đánh index mọi cột?
- `Index Scan` và `Index Only Scan` khác nhau chỗ nào?

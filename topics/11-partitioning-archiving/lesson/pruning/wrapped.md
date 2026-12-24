```sql
SELECT count(*) FROM logs
WHERE user_id = 42 AND date_trunc('month', created_at) = '2025-06-01';
```

👉 Có nhắc tới `created_at`, mà vẫn mở **12/12 partition**, đúng 38 trang như không lọc.

**Vì sao:** Postgres biết partition tháng 6 chứa `created_at` từ 1/6 đến 1/7. Nó không biết gì về `date_trunc('month', created_at)`. Với nó, kết quả của hàm có thể là bất cứ thứ gì.

Lỗi y hệt đã gặp ở index thường (chủ đề 02): **bọc cột trong hàm là làm mất tác dụng của nó**. Các biến thể hay gặp: `created_at::date = ...`, `EXTRACT(month FROM created_at) = 6`, `to_char(...)`.

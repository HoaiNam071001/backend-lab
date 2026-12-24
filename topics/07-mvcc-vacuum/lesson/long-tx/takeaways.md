### Khi bảng phình dù autovacuum vẫn chạy

```sql
SELECT pid, state, age(backend_xmin) AS tuoi, now() - xact_start AS mo_tu, left(query, 60)
FROM pg_stat_activity
WHERE backend_xmin IS NOT NULL ORDER BY age(backend_xmin) DESC;
```

Dòng đầu tiên là nghi phạm. Nếu không thấy ai, xem thêm `pg_replication_slots` (replica chết để lại slot) và `pg_prepared_xacts` (chủ đề 26). Hai thứ này cũng giữ rác y như vậy.

### Cần nhớ

- Transaction ngắn không chỉ để nhả khóa sớm, mà còn để VACUUM làm việc được.
- Đặt `idle_in_transaction_session_timeout` cho mọi database production.
- Cảnh báo khi có transaction mở quá vài phút.

### Câu hỏi phỏng vấn hay gặp

- Transaction chỉ đọc, không khóa ai, vậy mở lâu có hại gì?
- `idle in transaction` là gì, vì sao nguy hiểm?
- Bảng phình dù autovacuum vẫn chạy, bạn tìm nguyên nhân thế nào?

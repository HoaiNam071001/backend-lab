```sql
BEGIN;
SELECT * FROM outbox WHERE sent_at IS NULL
ORDER BY id LIMIT 10 FOR UPDATE SKIP LOCKED;
-- gửi đi
UPDATE outbox SET sent_at = now() WHERE id = ANY($1);
COMMIT;
```

👉 Mất **0**, trùng **10**. Relay chết ở giữa thì dấu bị rollback, lần sau gửi lại.

`SKIP LOCKED` cho phép chạy nhiều relay cùng lúc, mỗi cái lấy phần khác nhau (chủ đề 9).

Điều kiện `sent_at IS NULL` không quan tâm id nhỏ hay lớn, nên đơn COMMIT chậm vẫn được thấy ở lượt sau.

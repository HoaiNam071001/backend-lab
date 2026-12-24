Đánh dấu từng dòng thay vì nhớ một con số. Nhưng đánh dấu lúc nào?

```sql
UPDATE outbox SET sent_at = now() WHERE sent_at IS NULL RETURNING *;
-- COMMIT, rồi gửi
```

👉 **10 đơn bị mất**. Relay chết sau khi đánh dấu, trước khi gửi. Dòng đó mang dấu "đã gửi" nên không ai đụng tới nữa.

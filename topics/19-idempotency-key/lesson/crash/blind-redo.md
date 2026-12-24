```sql
-- giành lại dòng đang xử lý nếu đã quá hạn (lease)
ON CONFLICT (key) DO UPDATE SET locked_at = clock_timestamp()
WHERE idempotency_keys.response IS NULL
  AND idempotency_keys.locked_at < clock_timestamp() - interval '200 ms'
```

Thêm **hạn giữ chỗ**: quá hạn mà chưa xong thì coi như người giữ đã chết, người sau làm lại từ đầu.

👉 Client có câu trả lời ở lần gọi thứ ba. Nhưng cổng thanh toán đã trừ tiền **2 lần**.

Biết người kia chết không có nghĩa là biết nó đã làm tới đâu.

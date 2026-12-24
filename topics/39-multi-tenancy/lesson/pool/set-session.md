```sql
SET app.tenant = '10';      -- sống tới khi đóng connection
SELECT * FROM orders;
```

👉 300 request, **30 request thấy đơn của khách khác**. Lần đầu tiên: request số 10 của khách 1 nhận được đơn của khách 10.

Lỗi chỉ có khi connection được dùng lại. Trên máy của bạn, chạy thử từng request một với một khách, không bao giờ thấy.

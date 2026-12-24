```go
sig := sign(body, timestamp)                       // ký cả thời gian
if abs(now - timestamp) > 5*time.Minute { return 401 }
```

**Ý tưởng:** request có hạn dùng. Thời gian nằm **trong** phần được ký, nên kẻ xấu không sửa cho mới lại được.

👉 Bản gửi lại sau hơn một giờ: bị chặn. Nhưng 20 bản gửi lại ngay thì **lọt cả 20**. Trong 5 phút, gửi được rất nhiều lần.

Sao không đặt hạn 1 giây? Vì đồng hồ hai server lệch nhau, và mạng có lúc chậm. Hạn quá ngắn thì chặn oan request thật. 5 phút là con số nhiều hệ thống dùng (Stripe, AWS).

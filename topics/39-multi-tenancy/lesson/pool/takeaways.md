### Cần nhớ

- Dùng pool thì đừng để lại gì trên connection. `SET LOCAL` luôn an toàn hơn `SET`.
- PgBouncer ở chế độ transaction thì **bắt buộc** `SET LOCAL`: mỗi transaction có thể nằm trên một connection khác nhau.
- Thiết kế để khi thiếu thông tin thì **đóng cửa** (fail closed), không phải mở cửa.
- `NULLIF(..., '')` cần thiết, vì sau `SET LOCAL` biến trở về chuỗi rỗng, không phải NULL. Ép chuỗi rỗng sang `int` sẽ báo lỗi.

### Đặt ở một chỗ duy nhất

Viết một hàm `WithTenant(ctx, tenantID, func(tx) error)` và chỉ cho phép chạm database qua hàm đó. Quên khai báo thì code không biên dịch được, chắc chắn hơn mọi lời nhắc.

### Đừng quên những chỗ khác

Cùng lỗi này có ở mọi thứ dùng chung: key trong Redis thiếu `tenant_id`, file trên S3, biến toàn cục, message trong queue.

### Câu hỏi phỏng vấn hay gặp

- `SET` và `SET LOCAL` khác nhau thế nào? Vì sao quan trọng khi có pool?
- "Fail closed" nghĩa là gì? Cho ví dụ.

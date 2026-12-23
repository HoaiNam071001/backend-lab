### Chọn cách nào

| Bên gửi là | Khi đầy thì |
|---|---|
| Người dùng, service khác qua HTTP/gRPC | Từ chối ngay, 503 hoặc 429 |
| File, Kafka, batch job | Bắt chờ |
| Số liệu, log không quan trọng | Bỏ bớt và đếm số đã bỏ |

### Cần nhớ

1. Mọi hàng đợi phải có giới hạn, và giới hạn suy ra từ **thời gian chờ chấp nhận được**.
2. Theo dõi độ dài hàng đợi và số lần từ chối. Hai số này báo quá tải sớm hơn CPU.
3. Trước khi làm, kiểm tra `ctx.Err()`: client đã bỏ đi thì bỏ luôn việc đó (chủ đề 16).
4. Từ chối phải **rẻ**. Đừng truy vấn DB rồi mới từ chối.

Chủ đề 54 (load shedding) đi tiếp: chọn từ chối ai trước khi quá tải.

### Câu hỏi phỏng vấn hay gặp

- Channel buffer nên đặt bao nhiêu? Vì sao không đặt 1 triệu cho chắc?
- Hệ thống quá tải, CPU 100% nhưng khách toàn thấy timeout. Chuyện gì đang xảy ra?

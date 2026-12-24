# Ghi chú: Inbox và consumer idempotent

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Hàng đợi giao ít nhất một lần, nên message có lúc tới hai lần, thậm chí cùng một lúc. Và một message hỏng có thể chặn mọi message phía sau.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/24-inbox-idempotent-consumer/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Trùng**: 90 message, giao 150 lần.

| Cách | Cộng thừa |
| --- | --- |
| Nhận là làm | 60 |
| Kiểm tra trước | 30 |
| Inbox | 0 |

**Message hỏng**: 200 message, cái thứ 20 hỏng hẳn, 13 cái lỗi tạm thời.

| Cách | Xong | Còn kẹt | Bỏ mất | Để riêng |
| --- | --- | --- | --- | --- |
| Thử mãi (sau 1 giờ) | 19 | 181 | 0 | 0 |
| Bỏ qua | 186 | 0 | 14 | 0 |
| Dead letter | 199 | 0 | 0 | 1 |

## Cách chọn và vì sao

- `INSERT ... ON CONFLICT DO NOTHING` vào bảng inbox, cùng transaction với công việc.
- Thử lại có giới hạn, rồi chuyển sang dead letter queue có cảnh báo.

## Đánh đổi và giới hạn

- Bài `duplicate` chạy trên Postgres thật. Bài `poison` là mô phỏng theo thời gian ảo.
- Inbox chỉ bảo vệ việc nằm trong cùng database. Email hay API ngoài cần idempotency key.
- Bảng inbox phải được dọn, và phải giữ lâu hơn thời gian message có thể bị gửi lại.

## Tài liệu nên đọc

- https://microservices.io/patterns/communication-style/idempotent-consumer.html
- https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
- https://www.postgresql.org/docs/16/sql-insert.html#SQL-ON-CONFLICT

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

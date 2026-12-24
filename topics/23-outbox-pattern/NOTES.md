# Ghi chú: Outbox pattern

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Lưu vào database và gửi message là hai hệ thống, không có transaction chung. Chết ở giữa thì hoặc mất message, hoặc báo về một đơn không có thật.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/23-outbox-pattern/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Báo đơn hàng**: 200 đơn.

| Cách | Không được báo | Báo đơn không có thật | Gửi trùng |
| --- | --- | --- | --- |
| COMMIT rồi gửi | 10 | 0 | 0 |
| Gửi rồi COMMIT | 0 | 14 | 0 |
| Outbox | 0 | 0 | 40 |

**Relay**: 100 đơn, một nửa COMMIT chậm.

| Cách | Không được gửi | Gửi trùng |
| --- | --- | --- |
| Nhớ id cuối cùng | 50 | 0 |
| Đánh dấu rồi gửi | 10 | 0 |
| Gửi rồi đánh dấu | 0 | 10 |

## Cách chọn và vì sao

- Ghi sự kiện vào bảng `outbox` cùng transaction với dữ liệu.
- Relay tìm theo `sent_at IS NULL`, gửi trước rồi mới đánh dấu.
- Bên nhận phải chịu được trùng (chủ đề 24).

## Đánh đổi và giới hạn

- Postgres là thật, hàng đợi là bản thu nhỏ trong Go.
- Cú chết và lần COMMIT hỏng được đặt sẵn theo nhịp, nên tỉ lệ không giống ngoài đời.
- Nhiều relay thì mất thứ tự giữa các sự kiện.

## Tài liệu nên đọc

- https://microservices.io/patterns/data/transactional-outbox.html
- https://debezium.io/documentation/reference/stable/transformations/outbox-event-router.html
- https://www.postgresql.org/docs/16/sql-select.html#SQL-FOR-UPDATE-SHARE

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

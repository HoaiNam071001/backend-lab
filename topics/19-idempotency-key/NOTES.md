# Ghi chú: Idempotency key

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Mạng đứt sau khi server đã làm xong, client không biết nên gọi lại. Không có idempotency key thì trừ tiền nhiều lần. Có key mà làm sai thì vẫn trừ nhiều lần, hoặc mất thanh toán trong im lặng.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/19-idempotency-key/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**5 request cùng lúc**

| Cách | Trừ tiền | Câu trả lời khác nhau |
| --- | --- | --- |
| Không key | 5 | 5 |
| Kiểm tra trước | 5 | 5 |
| Giữ chỗ bằng khóa duy nhất | 1 | 1 |

Với 40 request: 40, 40 và 1.

**Cùng key, khác số tiền**: không so nội dung thì trả 200 OK cho khoản 500 dù chỉ có khoản 10. So hash thì trả 422.

**Server chết sau khi cổng đã trừ tiền**

| Cách | Trừ tiền | Client có câu trả lời |
| --- | --- | --- |
| Báo 409 | 1 | Không |
| Quá hạn thì làm lại | 2 | Có |
| Làm lại, kèm key cho cổng | 1 | Có |

## Cách chọn và vì sao

- Việc nằm trong cùng DB: giữ chỗ, làm và lưu câu trả lời trong một transaction.
- Có gọi ra ngoài: ba bước, có hạn giữ chỗ, truyền key cho phía sau.
- Luôn so hash nội dung.

## Đánh đổi và giới hạn

- Cổng thanh toán ở đây là giả lập trong bộ nhớ.
- Chưa làm: xóa key hết hạn, khóa theo từng người dùng.

## Tài liệu nên đọc

- https://stripe.com/blog/idempotency
- https://docs.stripe.com/api/idempotent_requests
- https://www.postgresql.org/docs/16/sql-insert.html#SQL-ON-CONFLICT

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

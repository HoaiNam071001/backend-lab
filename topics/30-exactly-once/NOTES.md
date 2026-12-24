# Ghi chú: Exactly-once là gì

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Làm việc và lưu vị trí là hai bước. Chết ở giữa thì hoặc mất, hoặc trùng. "Exactly-once" của Kafka chỉ gộp được những việc nằm trong Kafka.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/30-exactly-once/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Chết giữa chừng**: 1.000 message, chết 20 lần.

| Cách | Mất | Làm hai lần |
| --- | --- | --- |
| Lưu vị trí trước | 20 | 0 |
| Làm trước | 0 | 20 |
| Làm trước + nhớ đã làm | 0 | 0 |

**Transaction của Kafka**

| Cách | Trùng ở topic B | Email trùng |
| --- | --- | --- |
| Không transaction | 20 | 20 |
| Transaction, email bên trong | 0 | 20 |
| Transaction, email tách riêng | 0 | 0 |

## Cách chọn và vì sao

- Ít nhất một lần, cộng với bỏ qua cái trùng.
- Kafka transaction chỉ khi đọc từ Kafka và ghi lại vào Kafka.
- Việc ra ngoài thì kèm khóa chống trùng.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Chưa chạy với Kafka thật.
- Bản cuối cần dịch vụ email hỗ trợ khóa chống trùng. Không có thì đành chấp nhận lâu lâu trùng một email.

## Tài liệu nên đọc

- https://www.confluent.io/blog/exactly-once-semantics-are-possible-heres-how-apache-kafka-does-it/
- https://kafka.apache.org/documentation/#semantics
- https://bravenewgeek.com/you-cannot-have-exactly-once-delivery/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

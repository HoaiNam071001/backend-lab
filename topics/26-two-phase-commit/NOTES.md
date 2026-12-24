# Ghi chú: Two-phase commit

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Commit trên hai database thì luôn có khe hở ở giữa. 2PC đóng khe đó bằng cách hỏi trước rồi mới ra lệnh, đổi lại mọi bên phải giữ khóa và chờ nếu người điều phối chết.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/26-two-phase-commit/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Nguyên tử**: 60 lần chuyển, người điều phối chết 6 lần.

| Cách | Chuyển nửa vời | Tiền biến mất |
| --- | --- | --- |
| COMMIT lần lượt | 6 | 600 |
| 2PC, dọn bằng cách đoán | 3 | 300 |
| 2PC, đọc quyết định | 0 | 0 |

**Khách khác phải chờ**

| Cách | Chết 1 giây | Chết 3 giây |
| --- | --- | --- |
| 2PC | 1.010 ms | 3.013 ms |
| Outbox | 2,5 ms | (không đo) |

Với outbox, tiền ở trạng thái "đang đi đường" 1.076 ms.

## Cách chọn và vì sao

- Một database thì dùng transaction thường.
- Hai dịch vụ: outbox hoặc saga.
- 2PC chỉ khi mọi bên do mình quản lý, không được thấy trạng thái dở, và có người trực.

## Đánh đổi và giới hạn

- Cần `max_prepared_transactions` lớn hơn 0. Đã thêm vào `docker-compose.yml`, chạy lại `make up` để container nhận cấu hình mới. Thiếu thì giao diện báo rõ và test tự bỏ qua, kể cả trên CI.
- Hai "database" trong bài là hai transaction riêng trên cùng một Postgres.
- Người điều phối ở đây chỉ có một. Hệ thống thật nhân bản nó bằng Raft hoặc Paxos.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/sql-prepare-transaction.html
- https://www.postgresql.org/docs/16/view-pg-prepared-xacts.html
- https://martinfowler.com/articles/patterns-of-distributed-systems/two-phase-commit.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

# Ghi chú: XID wraparound

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Số transaction chỉ có 32 bit và dùng lại theo vòng. Dòng cũ không được freeze kịp thì Postgres phải ngừng nhận ghi để khỏi mất dữ liệu. Một transaction bỏ quên là đủ để cản việc freeze.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/48-xid-wraparound/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Vòng tròn** (mô phỏng XID 16 bit, 50.000 transaction)

| Cách | Ghi được | Biến mất | Bị từ chối |
| --- | --- | --- | --- |
| Không làm gì | 50.000 | 17.232 | 0 |
| Từ chối ghi | 31.768 | 0 | 18.232 |
| Freeze đều đặn | 50.000 | 0 | 0 |

**Tuổi của bảng** (Postgres thật, đốt 50.000 XID)

| Cách | age(relfrozenxid) |
| --- | --- |
| Không vacuum | 50.001 |
| Vacuum, có transaction bỏ quên | 50.000 |
| Vacuum, không ai cản | 0 |

**Tốc độ đốt**: ghi 3.000 dòng.

| Cách | XID đã tiêu | Hết nửa vòng với 1.000 dòng/giây |
| --- | --- | --- |
| Từng dòng | 3.000 | 24 ngày |
| Savepoint từng dòng | 3.001 | 24 ngày |
| Lô 50 | 60 | 1.215 ngày |
| Lô 1.000 | 3 | 24.306 ngày |

## Cách chọn và vì sao

- Không tắt autovacuum. Đặt `idle_in_transaction_session_timeout`.
- Cảnh báo theo `age(datfrozenxid)`: từ 500 triệu thì xem, từ 1 tỷ thì khẩn.
- Ghi theo lô. Tránh savepoint cho từng dòng.

## Đánh đổi và giới hạn

- Không ai đốt nổi 2,1 tỷ số trên máy cá nhân trong một buổi, nên lúc "hết số" chỉ là mô phỏng. Phần tuổi và tốc độ đốt thì đo trên Postgres thật.
- Bài `burn-rate` đếm XID của cả server. Có ứng dụng khác đang ghi thì số sẽ cao hơn.
- Chưa nói tới multixact, một bộ đếm khác cũng có thể cạn theo cách tương tự.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/routine-vacuuming.html#VACUUM-FOR-WRAPAROUND
- https://blog.sentry.io/transaction-id-wraparound-in-postgres
- https://www.postgresql.org/docs/16/runtime-config-client.html#GUC-IDLE-IN-TRANSACTION-SESSION-TIMEOUT

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

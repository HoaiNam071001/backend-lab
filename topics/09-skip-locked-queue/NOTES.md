# Ghi chú: Job queue bằng SKIP LOCKED

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Dùng một bảng Postgres làm hàng đợi. Ba câu hỏi: làm sao không lấy trùng, worker chết thì ai làm lại, và nhiều instance cùng có cron thì ai chạy.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/09-skip-locked-queue/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác, số trang và số query thì giống. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Lấy việc**, 8 worker, 80 job, mỗi job 10 ms.

| Cách | Job chạy trùng | Chạy cùng lúc | Thời gian |
|---|---|---|---|
| SELECT rồi UPDATE | 54 | 8 | 286 ms |
| FOR UPDATE | 0 | 1 | 925 ms |
| FOR UPDATE SKIP LOCKED | 0 | 8 | 182 ms |
| Nhận job rồi commit ngay | 0 | 8 | 126 ms |

FOR UPDATE với 16 worker: 944 ms, không nhanh thêm.

**Worker chết**, 20 job, chết 4 lần.

| Cách | Job kẹt | Thời gian |
|---|---|---|
| Chỉ đánh dấu running | 4 | chờ mãi |
| Giữ transaction | 0 | 366 ms |
| Lease 300 ms | 0 | 535 ms |

**Cron trên 3 instance**, đồng hồ lệch 100 ms, việc mất 50 ms.

| Cách | Số lần gửi |
|---|---|
| Không phối hợp | 3 |
| Chỉ advisory lock | 3 |
| Advisory lock + kiểm tra đã chạy | 1 |
| INSERT một dòng mỗi ngày | 1 |

## Cách chọn và vì sao

- Job ngắn: giữ transaction với `SKIP LOCKED`.
- Job dài: nhận rồi commit ngay, có lease và gia hạn.
- Cron: bản ghi "đã chạy" là bắt buộc, khóa chỉ là phụ.

## Đánh đổi và giới hạn

- Lease nghĩa là job có thể chạy hai lần, nên job phải idempotent.
- Hàng chục nghìn message mỗi giây thì nên dùng Kafka hoặc hệ thống queue riêng.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/sql-select.html#SQL-FOR-UPDATE-SHARE
- https://www.postgresql.org/docs/16/explicit-locking.html#ADVISORY-LOCKS
- https://riverqueue.com/docs

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

# Ghi chú: Migration không downtime

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

DDL cần khóa mạnh. Đang có query dài thì nó phải chờ, và mọi người đến sau chờ theo. Tạo index thường thì chặn ghi, đổi kiểu cột thì viết lại cả bảng trong lúc không ai dùng được.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/10-zero-downtime-migration/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

Tải nền: 8 goroutine gọi liên tục.

| Việc | Cách | Request chờ lâu nhất | Migration mất | Request làm được |
| --- | --- | --- | --- | --- |
| Thêm cột khi có báo cáo 1,5 s | ALTER thẳng | 1.424 ms | 1.422 ms | 113 |
|  | lock_timeout 50 ms + thử lại | 65 ms | 1.563 ms | 6.341 |
| Tạo index, 1 triệu dòng | CREATE INDEX | 887 ms | 875 ms | 42 |
|  | CONCURRENTLY | 6 ms | 949 ms | 4.457 |
| int → bigint, 500.000 dòng | ALTER COLUMN TYPE | 1.184 ms | 1.086 ms | 93 |
|  | Cột mới, chép dần | 26 ms | 2.285 ms | 9.726 |

Tạo index thường trên 3 triệu dòng: chặn ghi 3.026 ms. Chép dần không mất lần ghi nào.

Số "chờ lâu nhất" của các bản không chặn dao động theo đĩa: khi chạy lặp trên bảng nhỏ hơn, có lần lên tới khoảng 230 ms.

## Cách chọn và vì sao

- Mọi migration đều đặt `lock_timeout` và có vòng thử lại.
- Index trên bảng đang chạy: `CONCURRENTLY`, rồi kiểm tra `indisvalid`.
- Đổi kiểu cột trên bảng lớn: mở rộng, ghi cả hai, chép dần, thu gọn.

## Đánh đổi và giới hạn

- Cách không chặn luôn lâu hơn và nhiều bước hơn. Bảng nhỏ thì lệnh thường là đủ.
- Đổi kiểu cột xong, mỗi connection báo một lần `cached plan must not change result type`. Lần gọi lại có thể trúng một connection khác cũng còn statement cũ. Gặp thật khi soạn bài.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/sql-altertable.html#SQL-ALTERTABLE-NOTES
- https://www.postgresql.org/docs/16/sql-createindex.html#SQL-CREATEINDEX-CONCURRENTLY
- https://www.postgresql.org/docs/16/explicit-locking.html#LOCKING-TABLES

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

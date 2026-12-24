# Ghi chú: Partitioning và archiving

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Xóa dữ liệu cũ bằng `DELETE` ghi rất nhiều WAL, để lại rác và không trả đĩa. Chia partition thì xóa tháng cũ chỉ là bỏ một file, đổi lại query không lọc theo thời gian phải mở mọi partition.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/11-partitioning-archiving/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Xóa một tháng**

| Cách | 600.000 dòng | 3 triệu dòng | WAL (3 triệu) | Đĩa trả lại (3 triệu) |
| --- | --- | --- | --- | --- |
| Một câu DELETE | 24 ms | 697 ms | 51 MB | 0 |
| DELETE từng 5.000 | 64 ms | 409 ms (câu lâu nhất 16 ms) | 51 MB | 0 |
| DETACH rồi DROP | 23 ms | 33 ms | 0,1 MB | 47,5 MB |

**Partition phải mở** (12 tháng)

| WHERE | Partition | Trang |
| --- | --- | --- |
| Chỉ user_id | 12 | 38 |
| date_trunc(created_at) | 12 | 38 |
| Khoảng created_at | 1 | 4 |

## Cách chọn và vì sao

- Chia partition khi phải xóa dữ liệu cũ định kỳ và query thường có thời gian.
- Chưa chia được thì xóa từng đợt nhỏ.

## Đánh đổi và giới hạn

- Với bảng 600.000 dòng, `DELETE` nhanh ngang `DROP`. Bảng nhỏ thì đừng chia.
- Phải tạo sẵn partition tương lai.
- WAL đo trên cả server, nên việc khác chạy cùng lúc sẽ làm số này lớn hơn.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/ddl-partitioning.html
- https://github.com/pgpartman/pg_partman

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

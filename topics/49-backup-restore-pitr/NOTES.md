# Ghi chú: Backup và khôi phục (PITR)

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Bản sao làm theo cả lệnh xóa nhầm. Dump mỗi đêm mất phần trong ngày. Và backup chưa từng khôi phục thử thì rất có thể không dùng được.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/49-backup-restore-pitr/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Xóa nhầm bảng**: 14.500 đơn, xóa lúc 15 giờ, chụp lúc 2 giờ sáng.

| Cách | Đơn bị mất |
| --- | --- |
| Bản sao | 14.500 |
| Dump mỗi đêm | 3.900 |
| WAL, chạy tới hết | 14.500 |
| WAL, dừng đúng lúc | 0 |

**Kiểm tra backup**: 60 đêm, 24 bản hỏng.

| Cách | Bản hỏng không ai biết |
| --- | --- |
| Mã thoát | 24 |
| Cỡ file | 18 |
| Khôi phục thật | 0 |

**Postgres thật** (`pitr.sh`): chụp lúc 1.000 đơn, thêm 500, xóa bảng, lấy lại đủ 1.500. Riêng khôi phục mất 3 giây, cả script khoảng 23 giây.

## Cách chọn và vì sao

- Bản chụp hằng ngày + cất WAL liên tục, dùng pgBackRest hoặc wal-g.
- Tự động khôi phục thử, có cảnh báo cả khi job không chạy.
- Khôi phục ra database mới, không đè lên cái cũ.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Phần chạy trên Postgres thật là script `pitr.sh`, tách riêng khỏi giao diện.
- `pitr.sh` đã chạy được với Postgres 16 trên Windows, chưa chạy thử trong container.
- Giờ khôi phục 3 giây là của bảng rất nhỏ. Database lớn mất hàng giờ.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/continuous-archiving.html
- https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/
- https://pgbackrest.org/user-guide.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

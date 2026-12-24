# Ghi chú: Read replica và replication lag

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Bản sao luôn trễ. Người vừa ghi tải lại trang thì không thấy thứ mình ghi, và người xem nhảy giữa hai bản sao thì thấy dữ liệu lúc có lúc không.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/41-read-replica-lag/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Đọc lại thứ vừa ghi**: 12.000 lần ghi, bản sao trễ 50 ms, mỗi phút nghẽn 6 giây.

| Cách | Thấy dữ liệu cũ | Phải nhờ bản chính |
| --- | --- | --- |
| Đọc thẳng bản sao | 1.199 | 0% |
| Đọc bản chính trong 1 giây | 210 | 8,3% |
| Hỏi bản sao đã tới đâu | 0 | 1,0% |

**Thời gian chạy lùi**: 1.000 người, mỗi người tải 5 lần.

| Cách | Thấy rồi mất | Chưa thấy sau 5 lần |
| --- | --- | --- |
| Chia đều | 1.000 | 0 |
| Gắn theo người | 0 | 500 |

## Cách chọn và vì sao

- Đơn giản nhất: trả dữ liệu mới ngay trong response của lần ghi.
- Cần chắc: nhớ LSN, bản sao chưa tới thì đọc bản chính.
- Gắn mỗi người với một bản sao, loại bản sao trễ quá ngưỡng.
- Đọc để quyết định ghi thì luôn ở bản chính.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Không dựng replica thật. Hai câu SQL so LSN là lệnh thật của Postgres nhưng bài chưa chạy trên cặp máy thật.
- Bài này chia luân phiên giữa đúng hai bản sao, nên 100% người bị ảnh hưởng.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/warm-standby.html
- https://www.postgresql.org/docs/16/functions-admin.html#FUNCTIONS-RECOVERY-INFO-TABLE
- https://jepsen.io/consistency/models/read-your-writes

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

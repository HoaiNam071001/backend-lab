# Ghi chú: Distributed lock

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Khóa để ở Redis phải có hạn, không thì người giữ chết là kẹt mãi. Nhưng có hạn thì người giữ có thể đứng hình quá hạn rồi tỉnh dậy ghi đè lên kết quả của người sau.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/27-distributed-lock/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Đứng hình**: 1.000 lần, khóa có hạn 10 giây, 20 lần đứng hình 30 giây, 20 lần chết hẳn.

| Cách | Kẹt vĩnh viễn | Mất dữ liệu |
| --- | --- | --- |
| Không hạn | 20 | 0 |
| Có hạn | 0 | 20 |
| Có hạn + số thứ tự | 0 | 0 (từ chối 20 lần ghi muộn) |

**Mở khóa**: 1.000 lần, A quá hạn 513 lần.

| Cách | Hai người cùng làm |
| --- | --- |
| DEL thẳng | 524 |
| GET rồi DEL | 13 |
| Lua script | 0 |

## Cách chọn và vì sao

- Chỉ sợ tốn công: khóa Redis là đủ.
- Sợ sai dữ liệu: fencing token, do nơi lưu dữ liệu kiểm tra.
- Đã có Postgres: dùng khóa của Postgres, khỏi cần Redis.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Redis là bản thu nhỏ, chưa chạy với Redis thật.
- Fencing token cần nơi lưu biết so số. Gửi email hay gọi API không có chỗ để so.

## Tài liệu nên đọc

- https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html
- https://redis.io/docs/latest/develop/use/patterns/distributed-locks/
- http://antirez.com/news/101

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

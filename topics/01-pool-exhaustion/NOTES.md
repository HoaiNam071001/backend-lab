# Ghi chú: Connection pool cạn

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Request giữ connection trong lúc làm việc không liên quan tới DB. Pool hết, mọi request sau phải chờ rồi timeout, trong khi DB rảnh.
Hai biến thể khó thấy hơn: một request cần hai connection cùng lúc (pool tự deadlock), và `MaxIdleConns` mặc định bằng 2 làm connection bị đóng mở liên tục.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/01-pool-exhaustion/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác, số trang và số query thì giống. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Giữ connection lúc gọi API**: 60 request, API 100 ms, timeout 500 ms.

| Cách | Pool | Thất bại | p50 | p99 |
|---|---|---|---|---|
| Giữ connection | 5 | 40/60 | 500 ms | 500 ms |
| Pool gấp 4 | 20 | 0 | 225 ms | 327 ms |
| Trả connection sớm | 5 | 0 | 115 ms | 118 ms |

Pool gấp 4 với 200 request: vẫn thất bại 120/200.

**Mượn lồng nhau**: 10 request, pool 5.

| Cách | Thất bại | p99 |
|---|---|---|
| Hàm con tự mượn | 10/10 | 1.001 ms (hết timeout) |
| Truyền tx | 0 | 66 ms |
| Giới hạn pool - 1 request | 0 | 94 ms |

**MaxIdleConns**: 20 đợt, mỗi đợt 10 query.

| MaxIdleConns | Connection đã mở | Mỗi đợt |
|---|---|---|
| 2 (mặc định) | 162 | 350 ms |
| 10 | 10 | 32 ms |

## Cách chọn và vì sao

- Trả connection sớm là cách sửa gốc. Tăng pool chỉ để cứu nguy.
- Trong transaction luôn truyền `tx` xuống hàm con.
- `database/sql`: đặt `MaxIdleConns` bằng `MaxOpenConns`, thêm `ConnMaxIdleTime` và `ConnMaxLifetime`.

## Đánh đổi và giới hạn

- Trả sớm nghĩa là đọc và ghi không còn chung transaction: cần kiểm tra lại lúc ghi (chủ đề 13).
- Chưa làm: load test qua HTTP bằng k6, và PgBouncer.

## Tài liệu nên đọc

- https://go.dev/doc/database/manage-connections
- https://github.com/brettwooldridge/HikariCP/wiki/About-Pool-Sizing

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

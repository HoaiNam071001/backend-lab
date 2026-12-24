# Ghi chú: Rate limiter phân tán

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Nhiều server cùng giới hạn một khách thì phải đếm chung, và phải đếm trong một bước. Cách chia thời gian cũng quan trọng: cửa sổ cố định cho lọt gấp đôi ở chỗ giao nhau.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/22-distributed-rate-limiter/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Đếm chung**: 1.000 request, giới hạn 100, 8 server.

| Cách | Lọt qua |
| --- | --- |
| Mỗi server tự đếm | 800 |
| GET rồi SET | 1.000 |
| INCR | 100 |

**Chia thời gian**: giới hạn 100 mỗi giây.

| Cách | Giây đông nhất | Phải nhớ |
| --- | --- | --- |
| Giây tròn | 200 | 2 số |
| Nhớ từng request | 100 | 100 số |
| Xô token | 39 | 2 số |

## Cách chọn và vì sao

- Bộ đếm nằm ở Redis, dùng `INCR` hoặc Lua script.
- Mặc định chọn token bucket.
- Redis chết thì cho qua, kèm một giới hạn lỏng trong RAM.

## Đánh đổi và giới hạn

- Redis trong bài là bản thu nhỏ viết bằng Go, làm từng lệnh một và có độ trễ mạng giả. Chưa chạy với Redis thật.
- Mỗi request thêm một vòng mạng. Lấy trước một lô lượt thì bớt được, đổi lại kém chính xác.

## Tài liệu nên đọc

- https://redis.io/docs/latest/develop/use/patterns/distributed-locks/
- https://stripe.com/blog/rate-limiters
- https://blog.cloudflare.com/counting-things-a-lot-of-different-things/

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

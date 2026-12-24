# Ghi chú: Cache stampede

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Một key nóng hết hạn thì mọi request cùng lao vào database để tính lại cùng một thứ. Nhiều key được nạp cùng lúc thì cũng hết hạn cùng lúc.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/31-cache-stampede/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Key nóng**: 1.000 request mỗi giây, tính lại mất 300 ms, 5 server, 10 giây.

| Cách | Query cùng lúc | Tổng query | Chờ lâu nhất |
| --- | --- | --- | --- |
| Không làm gì | 300 | 1.800 | 300 ms |
| Singleflight | 5 | 35 | 300 ms |
| Khóa chung | 1 | 7 | 300 ms |
| Trả bản cũ | 1 | 7 | 0 ms |

**Cùng hết hạn**: 10.000 key, sống 5 phút.

| Cách | Trung bình | Giây đông nhất |
| --- | --- | --- |
| Cùng 5 phút | 28/giây | 2.000 |
| Lệch ±20% | 31/giây | 102 |

## Cách chọn và vì sao

- Singleflight trước.
- Chấp nhận được số liệu cũ một chút thì trả bản cũ và tính lại phía sau.
- TTL nào cũng có chút ngẫu nhiên.

## Đánh đổi và giới hạn

- Bài này là mô phỏng viết bằng Go, chạy theo thời gian ảo và hạt giống cố định, nên lần nào cũng ra cùng con số. Database trong bài luôn trả lời sau 300 ms. Database thật sẽ chậm dần khi bị dồn, nên thực tế tệ hơn.
- Trả bản cũ không hợp với số dư hay tồn kho.

## Tài liệu nên đọc

- https://pkg.go.dev/golang.org/x/sync/singleflight
- https://web.dev/articles/stale-while-revalidate
- https://en.wikipedia.org/wiki/Cache_stampede

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

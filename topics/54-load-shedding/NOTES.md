# Ghi chú: Load shedding và chống sập dây chuyền

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Quá tải thì phải bỏ bớt việc. Không bỏ thì server làm việc cho khách đã đi, từ chối nhầm thanh toán, hoặc ôm hết rồi chết và kéo cả cụm chết theo.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/54-load-shedding/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Việc của người đã đi**: 1.000/s, xử lý được 500/s, khách chờ 300 ms, 2 giây.

| Cách | Phục vụ kịp | Làm thừa | p50 |
| --- | --- | --- | --- |
| Làm lần lượt | 276 | 1.724 | 157 ms |
| Bỏ request không kịp | 1.115 | 0 | 288 ms |
| Mới nhất trước | 1.050 | 0 | 22 ms |

**Ưu tiên**: 20% là thanh toán.

| Cách | Thanh toán | Thống kê | Thanh toán p99 |
| --- | --- | --- | --- |
| Không phân biệt | 52% | 52% | 144 ms |
| Ngưỡng theo loại | 100% | 38% | 94 ms |
| Hai hàng | 100% | 38% | 31 ms |

**Sập dây chuyền** (mô phỏng): 4 máy, tải 85%, hỏng 1 máy. Nhận hết: còn 0 máy, phục vụ 32%. Tự giới hạn: còn 3 máy, 89%. Nhận hết ở tải 70%: còn 3 máy, 100%.

## Cách chọn và vì sao

- Bỏ request không còn kịp hạn trước khi làm.
- Quá tải thì bỏ việc ít quan trọng trước.
- Mỗi máy tự giới hạn, và chạy cụm dưới (N − 1) / N.

## Đánh đổi và giới hạn

- LIFO phục vụ người mới tới nhanh, nhưng người đã chờ lâu thì lỗi hẳn.
- Bài `cascade` là mô phỏng thời gian ảo, không tính retry của client. Có retry thì còn tệ hơn.

## Tài liệu nên đọc

- https://sre.google/sre-book/addressing-cascading-failures/
- https://sre.google/sre-book/handling-overload/
- https://queue.acm.org/detail.cfm?id=2839461

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

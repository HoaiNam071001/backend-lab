# Ghi chú: Lock bi quan vs lạc quan

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Đọc giá trị, tính trong code rồi ghi lại. Người khác chen vào giữa thì mất cập nhật. Mutex trong Go không giúp được khi có nhiều instance.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/13-pessimistic-vs-optimistic/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác, số trang và số query thì giống. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Mặc định** (20 người × 20 đơn, 1 sản phẩm): bản đọc rồi ghi bán 400 đơn, kho chỉ trừ 22.

**Theo mức tranh chấp**: 20 người × 50 đơn, xử lý 2 ms, trung vị 3 lần.

| Cách | 1 sản phẩm | 1.000 sản phẩm |
|---|---|---|
| FOR UPDATE | 336 đơn/s | 4.515 đơn/s |
| Cột version | 352 đơn/s, 16.210 lần làm lại | 5.753 đơn/s, 14 lần làm lại |
| Một câu UPDATE | 4.602 đơn/s | 6.196 đơn/s |

**Hai người sửa một form**, mỗi người 600 ms.

| Cách | Mất sửa đổi | Chờ mở form |
|---|---|---|
| Lưu đè | 1 | 0 ms |
| FOR UPDATE suốt lúc sửa | 0 | 561 ms |
| Version, báo 409 | 0 | 0 ms |
| Chỉ ghi cột đã sửa | 0 | 0 ms |

## Cách chọn và vì sao

- Viết được bằng một câu `UPDATE ... WHERE` thì dùng nó.
- Tranh cao, xử lý ngắn: `FOR UPDATE`.
- Tranh thấp, xử lý lâu hoặc có con người ở giữa: version.

## Đánh đổi và giới hạn

- Khi tranh cao, version nhanh ngang FOR UPDATE nhưng gửi thêm rất nhiều câu SQL vô ích.
- Vòng làm lại trong bài không có giới hạn; code thật phải có.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/explicit-locking.html#LOCKING-ROWS
- https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/If-Match

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

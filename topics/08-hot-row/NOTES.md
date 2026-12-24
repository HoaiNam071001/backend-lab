# Ghi chú: Hot row contention

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Mọi request cùng sửa một dòng thì xếp thành một hàng, vì khóa dòng giữ tới lúc commit. Thêm server hay connection không giúp được.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/08-hot-row/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Bộ đếm like**: 300 like, 20 người, giữ khóa 5 ms.

| Cách | Thời gian | Like/s | UPDATE bộ đếm |
| --- | --- | --- | --- |
| Một dòng | 1.806 ms | 166 | 300 |
| 4 ngăn | 479 ms | 627 | 300 |
| 16 ngăn | 203 ms | 1.475 | 300 |
| 64 ngăn | 116 ms | 2.597 | 300 |
| Gom trong RAM 50 ms | 106 ms | 2.822 | 3 |

Bản một dòng với 50 người thay vì 20: 1.947 ms, không nhanh hơn.

**Khóa dòng nóng sớm hay muộn**: 100 đơn, 3 bước × 5 ms.

| Thứ tự | Thời gian | Đơn/s |
| --- | --- | --- |
| Dòng nóng trước | 1.815 ms | 55 |
| Dòng nóng sau cùng | 106 ms | 940 |

## Cách chọn và vì sao

- Trước hết dời dòng nóng xuống cuối transaction. Không tốn gì.
- Vẫn chưa đủ: chia ngăn nếu cần đúng ngay, gom lại nếu trễ một chút không sao.

## Đánh đổi và giới hạn

- Chia ngăn làm việc kiểm tra điều kiện trên tổng ("còn hàng không") khó hơn.
- Gom trong RAM chỉ dùng cho số tính lại được.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/explicit-locking.html#LOCKING-ROWS
- https://discord.com/blog/how-discord-stores-trillions-of-messages

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

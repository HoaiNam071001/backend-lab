# Ghi chú: Isolation level thực tế

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Transaction không tự chống được hai người sửa cùng lúc. Lost update là hai người ghi đè cùng một dòng. Write skew là hai người đọc chung rồi ghi hai dòng khác nhau, làm hỏng một luật chung.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/05-isolation-levels/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Lost update**: 20 vòng.

| Cách | Vòng bị sai | Lỗi 40001 | Lần thử lại |
| --- | --- | --- | --- |
| READ COMMITTED | 20 | 0 | 0 |
| REPEATABLE READ | 0 | 20 | 20 |
| SERIALIZABLE | 0 | 20 | 20 |
| FOR UPDATE | 0 | 0 | 0 |
| UPDATE một câu | 0 | 0 | 0 |

Đặt số lần thử lại về 0 thì `REPEATABLE READ` và `SERIALIZABLE` cũng sai 20/20.

**Write skew**: 20 vòng.

| Cách | Vòng bị sai | Lỗi 40001 |
| --- | --- | --- |
| READ COMMITTED | 20 | 0 |
| REPEATABLE READ | 20 | 0 |
| SERIALIZABLE | 0 | 20 |
| FOR UPDATE | 0 | 0 |

## Cách chọn và vì sao

- Viết được trong một câu SQL thì viết một câu.
- Không được thì `FOR UPDATE` trên mọi dòng đã dùng để quyết định.
- Luật viết được thành ràng buộc của database thì dùng ràng buộc.
- `SERIALIZABLE` khi luật phức tạp, kèm vòng lặp thử lại.

## Đánh đổi và giới hạn

- Hai transaction được xếp đúng thứ tự xấu nhất, nên tỉ lệ sai 100% không phải tỉ lệ ngoài đời.
- Bản `FOR UPDATE` cố tình chờ 150 ms mỗi vòng, đừng dùng thời gian của nó để so sánh.
- Phantom chỉ được giải thích trong bài, chưa có thí nghiệm riêng.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/transaction-iso.html
- https://www.postgresql.org/docs/16/explicit-locking.html
- https://jepsen.io/consistency

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

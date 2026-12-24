# Ghi chú: Ledger bút toán kép

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Cột `balance` không giải thích được vì sao ra số đó. Transaction chặn được server chết giữa chừng nhưng không chặn được code tính sai. Bút toán kép làm sai là không ghi được, đổi lại đọc số dư phải cộng nhiều dòng, và chụp số dư sai mốc thì mất tiền.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/37-double-entry-ledger/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Bút toán kép**: 400 lần chuyển, 10 lần server chết, 14 lần tính sai phí 1.000 đồng.

| Cách | Tiền biến mất | Bị chặn lúc ghi |
| --- | --- | --- |
| Hai UPDATE | 114.000 | 0 |
| Trong transaction | 14.000 | 0 |
| Bút toán kép | 0 | 14 |

**Chụp số dư**

| Cách | Trang (300.000 dòng) | Trang (1 triệu) | Sai lệch |
| --- | --- | --- | --- |
| Cộng từ đầu | 1.911 | 6.370 | 0 |
| Mốc là id lớn nhất | 5 | (không đo) | thiếu 500.000 |
| Chờ người đang ghi | 5 | 5 | 0 |

## Cách chọn và vì sao

- Bút toán kép cho mọi thứ cần giải thích được. Để database kiểm tra tổng bằng 0.
- Cập nhật số dư trong cùng transaction nếu tài khoản không nóng. Nóng thì chụp định kỳ, có khóa.
- Đối soát hằng đêm.

## Đánh đổi và giới hạn

- Trigger chạy cho từng dòng, thêm một query mỗi dòng.
- Chụp có khóa làm người ghi vào tài khoản đó phải chờ trong lúc cộng.
- Trigger không chặn được `TRUNCATE` hay người có quyền tắt trigger. Xem chủ đề 47.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/sql-createtrigger.html
- https://www.postgresql.org/docs/16/explicit-locking.html#LOCKING-ROWS
- https://martinfowler.com/eaaDev/AccountingNarrative.html

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

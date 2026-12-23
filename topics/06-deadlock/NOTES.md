# Ghi chú: Deadlock

> Phần số liệu và nhận xét do Claude soạn sẵn. Phần "Rút ra của tôi" ở cuối để bạn tự điền khi học.

## Vấn đề

Hai transaction khóa cùng các dòng nhưng khác thứ tự, rồi chờ nhau thành vòng tròn. Postgres chờ 1 giây (`deadlock_timeout`) rồi hủy một bên với lỗi 40P01.
Biến thể ẩn: upsert hàng loạt theo thứ tự duyệt `map` của Go.

## Tái hiện và số đo

Chạy trên giao diện, hoặc `go test -v ./topics/06-deadlock/`.

Đo trên Intel Core Ultra 7 155U, Windows 11, Go 1.25.4, Postgres 16.11 chạy trực tiếp trên Windows (không qua Docker). Trên Linux hoặc Docker thời gian sẽ khác, số trang và số query thì giống. Chỗ nào không ghi rõ thì là một lần chạy, nên thời gian có dao động.

**Chuyển tiền ngược chiều**, 3 cặp.

| Cách | Thất bại | Deadlock | Mỗi cặp |
|---|---|---|---|
| Khóa theo người gửi | 3/6 | 3 | 1.049 ms |
| Khóa id nhỏ trước | 0 | 0 | 80 ms |
| Bắt 40P01 rồi chạy lại | 0 | 3 | 1.083 ms |

**Upsert hàng loạt**, 4 worker, 100 key.

| Cách | Batch bị hủy | Thời gian |
|---|---|---|
| Thứ tự map | 2/4 (mỗi lần chạy một khác) | 2.052 ms |
| Sắp xếp key | 0 | 51 ms |
| Một câu INSERT đã sắp xếp | 0 | 12 ms |

Log server khi ba worker chờ vòng tròn:

```
ERROR:  deadlock detected
DETAIL:  Process 34072 waits for ShareLock on transaction 2846; blocked by process 32432.
	Process 32432 waits for ShareLock on transaction 2845; blocked by process 23128.
	Process 23128 waits for ShareLock on transaction 2843; blocked by process 34072.
	Process 34072: INSERT INTO views (page, n) VALUES ($1, 1) ON CONFLICT (page) DO UPDATE SET n = views.n + 1
CONTEXT:  while inserting index tuple (0,1) in relation "views"
```

## Cách chọn và vì sao

Khóa theo thứ tự cố định là cách chính. Retry 40P01 là lưới an toàn cho những chỗ không lường trước.

## Đánh đổi và giới hạn

- Retry che lỗi nhưng vẫn mất 1 giây mỗi lần.
- Quy ước thứ tự phải áp dụng cho mọi service cùng ghi vào các bảng đó.

## Tài liệu nên đọc

- https://www.postgresql.org/docs/16/explicit-locking.html#LOCKING-DEADLOCKS

## Rút ra của tôi

(Tự điền: điều gì bất ngờ nhất, gặp ở đâu trong dự án thật, còn thắc mắc gì.)

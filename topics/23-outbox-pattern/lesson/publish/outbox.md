Đừng gửi gì cả. Chỉ **ghi lại là cần gửi**, vào một bảng trong cùng database, cùng transaction:

```sql
BEGIN;
INSERT INTO orders VALUES (7);
INSERT INTO outbox (order_id) VALUES (7);
COMMIT;
```

Hai dòng cùng có hoặc cùng không. Một tiến trình khác (gọi là **relay**) đọc bảng `outbox` và gửi đi.

👉 Mất **0**, báo nhầm **0**. Có **40 sự kiện trùng**, vì relay cũng có lúc chết sau khi gửi mà chưa kịp đánh dấu.

Như để thư vào hộp thư trước cửa thay vì tự chạy ra bưu điện: việc của bạn xong khi thư đã nằm trong hộp.

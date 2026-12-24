Bỏ việc commit cùng lúc. A làm phần của mình, và **trong cùng transaction** ghi lại việc còn nợ:

```sql
BEGIN;
UPDATE a_accounts SET balance = balance - 100 WHERE id = 1;
INSERT INTO a_outbox VALUES (1, 100);   -- "nhớ cộng 100 ở B"
COMMIT;                                  -- nhả khóa ngay
```

Một tiến trình khác đọc `a_outbox` rồi cộng ở B. Nó chết thì lúc sống lại làm tiếp, vì việc còn nằm trong bảng.

👉 Khách khác chờ **2,5 ms**. Số dư cuối cùng vẫn đúng.

Cái giá: trong khoảng **1.076 ms**, tiền đã rời A mà chưa tới B. Ai cộng hai bên lúc đó sẽ thấy thiếu 100. Trong thực tế người ta chấp nhận được, chỉ cần hiển thị "đang xử lý". Chuyển tiền liên ngân hàng ngoài đời cũng chạy như vậy.

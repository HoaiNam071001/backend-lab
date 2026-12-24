```sql
SELECT count(*) FROM logs WHERE user_id = 42;
```

👉 Bấm **Chạy**. Mở **12/12 partition**, chạm 38 trang. Có index `(user_id, created_at)` trên từng partition, nên mỗi lần tìm rất nhanh, nhưng phải tìm 12 lần.

12 lần thì vẫn chưa tới 1 ms. Nhưng nếu chia theo **ngày** và giữ 3 năm, con số là hơn 1.000 lần cho mỗi query.

Hỏi lại người dùng: có thật cần **mọi** log từ trước tới nay không? Thường câu trả lời là "30 ngày gần nhất", và chỉ cần thêm điều kiện đó.

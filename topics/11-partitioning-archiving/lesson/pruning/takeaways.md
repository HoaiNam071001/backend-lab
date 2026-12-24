### Chọn cột để chia

> Chia theo cột **có mặt trong WHERE của hầu hết query** và theo cách bạn **xóa** dữ liệu.

Nếu phần lớn query lọc theo `user_id` mà không có thời gian, chia theo tháng sẽ làm chúng chậm đi.

### Kiểm tra

```sql
EXPLAIN SELECT ...;     -- đếm xem có bao nhiêu partition xuất hiện
```

Với hàm như `now()`, việc bỏ qua xảy ra lúc chạy, nên hãy xem `Subplans Removed: 11` trong kết quả `EXPLAIN`.

### Câu hỏi phỏng vấn hay gặp

- Partition có làm query nhanh hơn không? (Chỉ khi query lọc theo cột chia.)
- Vì sao `WHERE created_at::date = '2025-06-01'` không bỏ qua được partition nào?
- Partition khác sharding ở đâu? (Partition vẫn nằm trong một server, chủ đề 40.)

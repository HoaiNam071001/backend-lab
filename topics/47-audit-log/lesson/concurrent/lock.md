```sql
SELECT pg_advisory_xact_lock(47);    -- mỗi lúc một transaction được đi tiếp
```

👉 Chuỗi thẳng tắp. Nhưng thông lượng từ gần 2.000 xuống còn **124 việc/giây**.

Khóa giữ tới lúc commit, nên **mọi** việc trong hệ thống có ghi nhật ký giờ xếp thành một hàng. Thử tăng **Phần còn lại của transaction** lên 20 ms: còn **34 việc/giây**.

Nhật ký là việc phụ mà lại quyết định tốc độ của việc chính. Ổn với hệ thống ít ghi. Hoặc lấy khóa **sau cùng**, ngay trước commit, như chủ đề 08.

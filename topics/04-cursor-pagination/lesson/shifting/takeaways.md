- Phân trang trên dữ liệu đang thay đổi thì dùng cursor, ngay cả khi bảng nhỏ.
- Luôn thêm cột duy nhất vào cuối `ORDER BY`. Thiếu nó, ngay cả `OFFSET` cũng có thể trả các bài trùng thời gian theo thứ tự khác nhau giữa hai lần gọi.
- Script đồng bộ hay dính lỗi "sót vì trùng thời gian" nhất: `WHERE updated_at > lần_chạy_trước`.
- Viết test với **dữ liệu trùng thời gian** và **có thay đổi giữa hai trang**.

**Câu hỏi phỏng vấn:** *"Người dùng báo cuộn danh sách thấy bài lặp lại. Nguyên nhân là gì, sửa thế nào?"*

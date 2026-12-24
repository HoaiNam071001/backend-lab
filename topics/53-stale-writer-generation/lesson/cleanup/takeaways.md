### Dọn dẹp an toàn

1. **Ràng buộc trong database** (khóa ngoại) nếu có thể.
2. **Đánh dấu trước, xóa sau**: đặt `deleted_at`, vài ngày sau không ai dùng thì xóa thật. Có đường quay lại.
3. **Giới hạn mức thiệt hại**: job từ chối chạy nếu sắp xóa quá nhiều, hoặc nếu kết quả là rỗng. Danh sách IP rỗng gần như chắc chắn là lỗi, không bao giờ nên được áp dụng.

### Cần nhớ

- Lỗi lớn thường là **hai lỗi nhỏ gặp nhau**. Worker chậm ghi đè, cộng với job dọn dẹp. Từng cái riêng lẻ thì hệ thống còn chịu được.
- `READ COMMITTED` chờ khóa xong chỉ đọc lại **dòng bị khóa**, không đọc lại các bảng khác trong cùng câu.

### Câu hỏi phỏng vấn hay gặp

- Kể một sự cố lớn mà bạn biết và nguyên nhân gốc của nó. (Sự cố DynamoDB 2025 là một lựa chọn tốt.)
- Vì sao có `FOR UPDATE` rồi mà vẫn có thể race?
- Dùng ràng buộc của DB hay kiểm tra trong code, bạn chọn thế nào?

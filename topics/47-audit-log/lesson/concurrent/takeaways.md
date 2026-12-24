### Chọn cách nào

- Dưới vài chục việc mỗi giây: **khóa**. Ít thứ phải vận hành.
- Nhiều hơn: **nối sau**. Nhớ theo dõi độ trễ: tiến trình nối chết mà không ai biết thì nhật ký không còn được bảo vệ.
- Hoặc **nhiều chuỗi**: mỗi khách hàng một chuỗi, mỗi chuỗi một khóa riêng. Kiểm tra độc lập được, và khách này không làm chậm khách kia.

### Phải thật sự chỉ có một người nối

Chạy hai bản của tiến trình nối là quay lại lỗi cũ. Trong bài, `UNIQUE (event_id)` chặn được việc nối trùng một việc. Muốn chắc hơn thì đặt `UNIQUE (prev)`: rẽ nhánh sẽ thành lỗi ngay lúc ghi, thay vì phát hiện lúc kiểm toán.

### Câu hỏi phỏng vấn hay gặp

- Vì sao đặt trong transaction mà vẫn rẽ nhánh?
- Làm sao có thứ tự toàn cục mà không bắt mọi người xếp hàng?

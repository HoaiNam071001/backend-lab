### Cần nhớ

- Bảng đọc là **bản chép**. Xóa đi dựng lại từ sự kiện bất cứ lúc nào. Đây là món quà lớn nhất của event sourcing: thêm một báo cáo mới thì chạy lại từ đầu, có luôn dữ liệu quá khứ.
- Lưu vị trí **cùng transaction** với bảng đọc.
- Bảng đọc ở nơi khác (Redis, Elasticsearch) thì không có transaction chung. Khi đó lưu kèm `last_event_id` vào từng bản ghi, thấy sự kiện cũ hơn thì bỏ qua.

### Bảng đọc luôn trễ một chút

Khách nạp tiền xong, tải lại trang mà chưa thấy. Cách xử lý giống đọc từ replica ở chủ đề 8: trả luôn kết quả mới trong response, hoặc chờ bảng đọc theo kịp phiên bản vừa ghi.

### Một cái bẫy với `id` tự tăng

Transaction lấy số 5 có thể commit **sau** transaction lấy số 6. Projector đọc tới 6 rồi thì không bao giờ quay lại lấy 5. Trong bài chỉ có một người ghi nên không gặp. Cách chụp số dư ở chủ đề 37 cũng dính đúng bẫy này.

### CQRS không cần event sourcing

Một view hay một bảng tổng hợp cập nhật bằng job cũng đã là tách đọc và ghi. Nên bắt đầu từ đó.

### Câu hỏi phỏng vấn hay gặp

- Projection bị lệch thì sửa thế nào?
- Làm sao để mỗi sự kiện được tính đúng một lần?

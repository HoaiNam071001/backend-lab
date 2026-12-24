### Cần nhớ

- Cứ thấy "ghi database rồi gọi ra ngoài" là có khe hở. Ra ngoài là Kafka, email, webhook, Redis, API khác.
- Sự kiện nằm **cùng database, cùng transaction** với dữ liệu.
- Outbox cho **ít nhất một lần**, không phải đúng một lần.

### Relay lấy dữ liệu thế nào?

| Cách | Hợp với |
|---|---|
| Đọc bảng mỗi giây | Phần lớn dự án. Bắt đầu từ đây |
| Thêm `LISTEN/NOTIFY` để đánh thức | Cần nhanh hơn một giây |
| Đọc thẳng WAL (Debezium) | Lượng lớn, và chịu vận hành thêm một hệ thống |

### Nhớ dọn bảng

Dòng đã gửi thì xóa, hoặc chia partition theo ngày rồi bỏ cả ngày (chủ đề 11). Không thì vài tháng sau `outbox` là bảng lớn nhất của bạn.

### Câu hỏi phỏng vấn hay gặp

- Làm sao ghi database và gửi Kafka mà không mất message?
- Vì sao outbox vẫn có thể gửi trùng?

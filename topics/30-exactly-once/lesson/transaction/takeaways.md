### Cần nhớ

- "Exactly-once" của Kafka đúng cho chuỗi **Kafka → tính toán → Kafka**. Ra khỏi Kafka là hết.
- Người đọc phải đặt `isolation.level=read_committed`, không thì vẫn thấy message của transaction bị hủy.
- Kết quả ghi vào Postgres thì khỏi cần Kafka transaction: lưu mã message **cùng transaction** với dữ liệu là đủ (chủ đề 24).

### Idempotent producer

`enable.idempotence=true` là chuyện khác, nhỏ hơn: chống trùng khi **producer thử lại** vì mạng lỗi. Client Java từ 3.0 bật sẵn. Nó không biết gì về việc ứng dụng của bạn khởi động lại rồi gửi lần nữa.

### Câu hỏi phỏng vấn hay gặp

- Kafka exactly-once hoạt động thế nào, và giới hạn ở đâu?
- Idempotent producer khác transactional producer ra sao?

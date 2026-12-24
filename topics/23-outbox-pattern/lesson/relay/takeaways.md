### Cần nhớ

- Id tự tăng **không** phải thứ tự COMMIT. Đừng dùng "id lớn nhất đã thấy" để đọc bảng đang có người ghi. Bẫy này cũng có ở chủ đề 37 và 38.
- Gửi trước, đánh dấu sau.
- Tạo index một phần: `CREATE INDEX ON outbox (id) WHERE sent_at IS NULL`. Index luôn nhỏ, dù bảng có hàng triệu dòng đã gửi.

### Thứ tự

Chạy nhiều relay thì mất thứ tự. Cần đúng thứ tự cho từng đơn hàng thì chạy một relay, hoặc chia relay theo `order_id`.

### Nên theo dõi

**Tuổi của dòng chưa gửi cũ nhất.** Relay chết thì con số này tăng đều. Đếm số dòng thì không rõ bằng.

### Câu hỏi phỏng vấn hay gặp

- Vì sao đọc `WHERE id > last_id` có thể sót dòng?
- Relay chết giữa chừng thì chuyện gì xảy ra?

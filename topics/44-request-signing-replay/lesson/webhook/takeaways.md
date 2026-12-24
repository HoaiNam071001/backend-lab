### Nhận webhook cho đúng

1. Đọc byte gốc, giới hạn kích thước.
2. Kiểm tra chữ ký và timestamp.
3. Ghi sự kiện vào DB, khóa duy nhất theo `event_id`. Bên gửi **chắc chắn** sẽ có lúc gửi trùng.
4. Trả `200` ngay, rồi xử lý ở phía sau (chủ đề 09). Xử lý lâu thì họ tưởng lỗi và gửi lại.
5. Đừng tin thứ tự: "đã hoàn tiền" có thể tới trước "đã thanh toán".

### Câu hỏi phỏng vấn hay gặp

- Chữ ký webhook không khớp, bạn kiểm tra những gì, theo thứ tự nào?
- Vì sao phải trả `200` trước khi xử lý xong?

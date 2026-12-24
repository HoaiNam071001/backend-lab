### Cần nhớ

- **Không có key nào sống mãi.** Hạn là lời hứa "sai tối đa bao lâu".
- Hỏi người làm nghiệp vụ một câu: "số này cũ tối đa bao lâu thì chấp nhận được?" Câu trả lời chính là TTL.

### Bốn cấp độ, từ rẻ tới đắt

1. Chỉ có TTL, không xóa gì cả
2. TTL + xóa sau khi ghi
3. TTL + xóa qua outbox
4. TTL + xóa qua nhật ký của database (CDC)

Phần lớn hệ thống dừng ở cấp 2 là ổn.

### Câu hỏi phỏng vấn hay gặp

- Ghi database xong mà xóa cache lỗi thì xử lý thế nào?
- Đặt TTL dài hay ngắn dựa vào đâu?

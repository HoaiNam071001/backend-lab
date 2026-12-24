### Nonce khác idempotency key ở đâu?

| | Nonce | Idempotency key (chủ đề 19) |
|---|---|---|
| Chống | Kẻ xấu gửi lại | Client thật gọi lại vì lỗi mạng |
| Gặp lại thì | **Từ chối** | **Trả lại kết quả cũ** |
| Nhớ bao lâu | Vài phút | Vài giờ tới vài ngày |

API thanh toán cần cả hai. Client gọi lại thì dùng **nonce mới** nhưng **idempotency key cũ**.

### Cần nhớ

- Timestamp và nonce phải nằm **trong** phần được ký.
- Kiểm tra chữ ký **trước** khi lưu nonce, để người lạ không nhồi rác vào kho nonce.
- Đồng bộ đồng hồ (NTP). Đồng hồ lệch quá hạn là mọi request bị từ chối.

### Câu hỏi phỏng vấn hay gặp

- Chống replay attack thế nào?
- Có nonce rồi sao còn cần timestamp?

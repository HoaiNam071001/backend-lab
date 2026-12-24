### Giới hạn của nonce ngẫu nhiên

Nonce của GCM dài 12 byte. Với một khóa, khuyến nghị là không quá khoảng **4 tỷ** (2³²) lần mã hóa, để khả năng trùng ngẫu nhiên đủ nhỏ. Data key riêng cho từng tài liệu hay từng khách (bài 1) làm giới hạn này không còn là chuyện phải lo.

### Đừng tự ghép

- Go 1.24 trở lên có `cipher.NewGCMWithRandomNonce`: tự lo nonce, khỏi quên.
- Thư viện như Google Tink còn giấu luôn cả chuyện chọn thuật toán.
- Mật khẩu người dùng thì **không mã hóa**, mà băm bằng `argon2id` hoặc `bcrypt`.

### Câu hỏi phỏng vấn hay gặp

- Nonce có cần giữ bí mật không?
- Vì sao dùng lại nonce trong GCM lại nghiêm trọng?
- Làm sao tìm kiếm theo email khi cột email đã mã hóa? (Lưu thêm một cột HMAC của email để so khớp chính xác.)

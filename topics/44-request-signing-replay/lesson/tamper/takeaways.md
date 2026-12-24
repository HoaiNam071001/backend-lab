### HMAC hay chữ ký khóa công khai

| | HMAC | Chữ ký (Ed25519, RSA) |
|---|---|---|
| Bí mật | Hai bên cùng giữ | Chỉ bên gửi giữ khóa riêng |
| Tốc độ | Rất nhanh | Chậm hơn |
| Bên nhận tự tạo được chữ ký giả | Có | Không |
| Dùng khi | Hai hệ thống tin nhau, webhook | Cần bằng chứng với bên thứ ba, nhiều bên nhận |

### Cần nhớ

- Ký **mọi thứ** ảnh hưởng tới ý nghĩa của request.
- Đừng tự nghĩ ra thuật toán băm kiểu `sha256(secret + body)`. Cách ghép đó có lỗ hổng (length extension), HMAC sinh ra để tránh nó.
- HMAC không che giấu nội dung. Vẫn cần HTTPS.
- Hỗ trợ **hai bí mật cùng lúc** để đổi bí mật mà không phải dừng hệ thống.

### Câu hỏi phỏng vấn hay gặp

- HMAC khác hash thường ở đâu?
- Đã có HTTPS, sao còn phải ký request?
- Vì sao so sánh chữ ký bằng `==` là không an toàn?

### Xoay khóa không phải thuốc tiên

Bọc lại data key bảo vệ bạn khi **khóa chính** lộ mà kẻ xấu **chưa** kịp mở phong bì nào. Nếu họ đã lấy được data key thì đổi phong bì vô ích, phải mã hóa lại chính tài liệu đó.

### Làm đúng trong thực tế

- Lưu **số phiên bản khóa** cạnh mỗi phong bì, để lúc đang xoay vẫn đọc được cả hai loại.
- KMS thường tự xoay: bản mới dùng để bọc, bản cũ giữ lại để mở. Không phải chạy job nào.
- Mất khóa chính là mất **toàn bộ** dữ liệu. Sao lưu khóa cũng quan trọng như sao lưu database.

### Mã hóa này chống được ai?

Chống người trộm được ổ đĩa, file backup, hay bản dump database. **Không** chống được người chiếm được server ứng dụng, vì server đó có quyền nhờ KMS mở khóa.

### Câu hỏi phỏng vấn hay gặp

- Envelope encryption là gì, giải quyết vấn đề nào?
- Vì sao không gửi thẳng tài liệu tới KMS nhờ mã hóa? (KMS chỉ nhận dữ liệu rất nhỏ, AWS KMS là 4 KB, và mỗi lần là một chuyến mạng.)
- Khách hàng yêu cầu xóa dữ liệu, kể cả trong backup 7 năm. Làm sao?

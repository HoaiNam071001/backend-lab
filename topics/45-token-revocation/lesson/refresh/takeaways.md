### Cần nhớ

- Xoay token mà không phát hiện dùng lại thì **gần như vô ích**.
- Phát hiện nhanh hay chậm tùy vào chủ tài khoản mở app thường xuyên cỡ nào.

### Cái bẫy: báo động nhầm

Mạng chập chờn: app đổi token, server trả token mới, nhưng câu trả lời bị rớt. App thử lại bằng token cũ, và cả nhóm bị hủy oan. Hai tab cùng làm mới một lúc cũng vậy.

Cách thường dùng: cho phép dùng lại token cũ trong **vài giây**, và trả về đúng token mới đã cấp.

### Nên làm thêm

- Lưu refresh token ở cookie `HttpOnly`, `Secure`, `SameSite`. JavaScript không đọc được thì khó bị trộm hơn.
- Trong database chỉ lưu **bản băm** của token, như với mật khẩu.
- Có trang "các thiết bị đang đăng nhập" để người dùng tự xem.

### Câu hỏi phỏng vấn hay gặp

- Refresh token rotation là gì? Phát hiện token bị trộm thế nào?
- Vì sao phải hủy cả nhóm mà không chỉ token bị dùng lại?

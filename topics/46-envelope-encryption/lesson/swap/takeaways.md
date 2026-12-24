### Nên đưa gì vào AAD

Tên bảng, tên cột, id của dòng, id khách hàng. Nguyên tắc: mọi thứ trả lời câu "bản mã này **đáng lẽ** nằm ở đâu".

Đừng đưa vào thứ có thể đổi, như email hay tên. Đổi email xong là không giải mã được nữa.

### Vẫn chưa chống được

Kẻ xấu chép lại **bản mã cũ của chính mình**: hôm qua có 5 triệu, tiêu hết, rồi dán lại bản mã hôm qua. Đúng dòng, đúng cột, nên AAD khớp. Muốn chặn thì đưa thêm số phiên bản vào AAD và lưu số đó ở nơi khác, hoặc dùng sổ cái (chủ đề 37) và audit log nối chuỗi (chủ đề 47).

### Câu hỏi phỏng vấn hay gặp

- Mã hóa có xác thực (AEAD) khác mã hóa thường ở đâu?
- Có quyền ghi database mà không có khóa thì phá được gì?

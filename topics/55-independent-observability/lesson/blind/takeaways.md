### Câu hỏi để tự kiểm tra

> Nếu X chết, tôi còn nhìn thấy X chết không?

Thay X bằng từng thứ: registry, DNS, database chính, cụm Kubernetes, cả khu vực cloud, hệ thống đăng nhập.

### Không cần tách mọi thứ

Tách hoàn toàn thì tốn. Mức tối thiểu đáng có:

- Một chỗ nhỏ, chạy riêng, đo vài thứ quan trọng nhất từ **góc nhìn khách hàng**.
- Trang trạng thái và kênh liên lạc khẩn cấp nằm ở nhà cung cấp khác.
- Cách vào server khi SSO chết, và đã **thử** trong năm nay.

### Cách tìm phụ thuộc ẩn

Đọc sơ đồ thì không thấy hết. Tắt thử registry ở môi trường thử nghiệm rồi mở dashboard ra xem.

### Câu hỏi phỏng vấn hay gặp

- Vì sao không nên đặt monitoring chung cụm với ứng dụng?
- Prometheus làm gì khi service discovery không trả lời? (Thường giữ danh sách cũ. Nhưng phải kiểm tra với đúng loại discovery bạn dùng, và kiểm tra cả những chỗ khác nó dựa vào.)

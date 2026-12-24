### Cần nhớ

- Mặc định: **ghi database, rồi xóa cache, và key nào cũng có hạn**.
- Đừng ghi đè cache từ hai nơi mà không so phiên bản.
- Đừng xóa cache **trước** khi ghi database.
- Xóa sau khi transaction đã **COMMIT**. Xóa bên trong transaction thì người khác lại nạp giá cũ vào.

### Khi nào cần tới phiên bản?

Khi giá cũ gây thiệt hại thật: giá tiền, quyền truy cập, tồn kho. Còn ảnh đại diện cũ thêm một phút thì thôi.

### Hai kiểu khác

- **Write-through**: ứng dụng chỉ ghi vào cache, cache tự ghi xuống database. Đơn giản cho người dùng, nhưng cache phải biết về database.
- **Write-behind**: cache ghi xuống sau. Rất nhanh, và mất dữ liệu nếu cache chết.

### Câu hỏi phỏng vấn hay gặp

- Vì sao nên xóa cache thay vì cập nhật cache?
- Cache-aside vẫn còn race nào?

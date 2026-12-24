### Khoảng hở còn lại

Mốc gửi mỗi giờ thì sửa những dòng trong **giờ vừa qua**, trước khi mốc kịp đi, vẫn trót lọt. Hai mốc cách nhau càng ngắn, khoảng hở càng nhỏ.

Và hash chain chỉ **phát hiện**, không khôi phục. Muốn biết nội dung gốc thì phải có bản sao nhật ký ở nơi khác.

### Làm thêm

- App chỉ được `INSERT`: `REVOKE UPDATE, DELETE ON audit FROM app`. Rẻ, và chặn được app bị chiếm quyền.
- Ghi nhật ký **cùng transaction** với việc được ghi. Ghi sau thì có lúc việc xong mà nhật ký không có.
- **Chạy kiểm tra định kỳ**. Chuỗi hash mà không ai kiểm thì cũng như camera không ai xem.
- Đừng ghi mật khẩu, số thẻ vào nhật ký. Đã nối chuỗi thì không xóa được nữa. Cần xóa theo luật thì lưu bản mã hóa và hủy khóa (chủ đề 46).

### Câu hỏi phỏng vấn hay gặp

- Làm sao để admin database cũng không lén sửa được log?
- Hash chain không có mốc bên ngoài thì yếu ở đâu?

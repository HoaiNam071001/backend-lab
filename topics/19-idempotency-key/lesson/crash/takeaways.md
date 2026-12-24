### Bài học chung

> Muốn an toàn khi gọi lại, **mỗi chặng** trong chuỗi đều phải idempotent. Hở một chặng là hở cả chuỗi.

Cũng vì vậy mà "exactly-once" trên thực tế luôn là: gửi ít nhất một lần, cộng bên nhận biết bỏ qua bản trùng (chủ đề 24 và 30).

### Danh sách kiểm tra cho API có tác dụng phụ

- [ ] Giữ chỗ bằng khóa duy nhất, **trước** khi làm
- [ ] So nội dung với lần đầu
- [ ] Có hạn giữ chỗ để thu hồi khi server chết
- [ ] Truyền key tiếp cho dịch vụ phía sau
- [ ] Xóa key cũ định kỳ

### Câu hỏi phỏng vấn hay gặp

- Server chết sau khi trừ tiền ở cổng ngoài nhưng chưa ghi DB, xử lý thế nào?
- Vì sao không bọc cả lời gọi cổng thanh toán trong transaction?

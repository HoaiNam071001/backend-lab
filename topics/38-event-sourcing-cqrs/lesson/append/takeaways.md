### Cần nhớ

- Event sourcing: sự kiện là **sự thật**, trạng thái là thứ tính ra.
- `UNIQUE (stream, version)` là ràng buộc quan trọng nhất của bảng sự kiện. Thiếu nó thì mọi kiểm tra nghiệp vụ đều vô nghĩa khi có nhiều người.
- Sự kiện đặt tên ở **thì quá khứ**: `đã rút tiền`, không phải `rút tiền`. Chuyện đã xảy ra thì không từ chối được nữa.

### Stream dài thì sao?

Cộng 10.000 sự kiện cho mỗi lần rút là quá chậm. Lưu một **snapshot**: "tới phiên bản 9.900 thì số dư là X", rồi chỉ cộng phần sau. Mất snapshot cũng không sao, tính lại được.

Tốt hơn nữa là chọn stream ngắn: mỗi đơn hàng một stream, đừng cả cửa hàng một stream.

### Câu hỏi phỏng vấn hay gặp

- Event sourcing chống ghi đè đồng thời thế nào?
- Event sourcing khác bảng audit log ở chỗ nào? (Audit log là bản chép phụ, còn ở đây sự kiện là bản chính.)

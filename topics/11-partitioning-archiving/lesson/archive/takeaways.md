### Khi nào nên chia partition

- Xóa dữ liệu cũ theo định kỳ. Đây là lý do mạnh nhất.
- Bảng quá lớn so với RAM, mà phần lớn query chỉ đụng tới dữ liệu gần đây.

Bảng vài triệu dòng, không xóa định kỳ thì **đừng chia**. Index tốt là đủ.

### Cần nhớ

- Chuyển một bảng đang có dữ liệu sang partition không có lệnh nào làm sẵn: phải tạo bảng mới rồi chép dần, theo khuôn của chủ đề 10.
- Vài chục đến vài trăm partition thì ổn. Hàng nghìn thì lập kế hoạch query bắt đầu chậm.
- Khóa chính và ràng buộc duy nhất phải chứa cột chia, nên không thể đảm bảo `id` là duy nhất trên toàn bảng chỉ bằng ràng buộc.

### Câu hỏi phỏng vấn hay gặp

- Xóa 100 triệu dòng cũ khỏi bảng đang chạy, bạn làm thế nào?
- Vì sao `DELETE` nhiều làm replica bị trễ?

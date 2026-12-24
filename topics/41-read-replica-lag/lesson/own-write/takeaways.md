### Cần nhớ

- Bản sao **luôn** trễ. Câu hỏi là trễ bao nhiêu, vào lúc tệ nhất.
- Chỉ **người vừa ghi** mới cần thấy ngay. Người khác thấy chậm 50 ms chẳng ai biết. Tên của lời hứa này là **read-your-writes**.

### Cách đơn giản hơn, thử trước

- Trả luôn dữ liệu mới trong response của lần ghi. Giao diện khỏi phải đọc lại.
- Những trang nhạy cảm (số dư, thanh toán) thì luôn đọc bản chính.

### Đừng đọc bản sao để ra quyết định

"Đọc số dư từ bản sao, đủ thì trừ ở bản chính" là lost update, chỉ khác là cửa sổ lỗi rộng cả giây. Đọc để **hiển thị** thì được, đọc để **ghi** thì phải ở bản chính.

### Đo độ trễ

```sql
SELECT application_name, replay_lag FROM pg_stat_replication;
```

### Câu hỏi phỏng vấn hay gặp

- Người dùng vừa sửa xong mà không thấy thay đổi. Bạn nghi điều gì?
- Vì sao không dùng luôn sao chép đồng bộ? (Mỗi lần ghi phải chờ bản sao, và bản sao chết thì ghi cũng dừng.)

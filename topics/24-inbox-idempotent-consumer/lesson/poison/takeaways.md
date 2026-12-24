### Cần nhớ

- Phân biệt **lỗi tạm thời** (mạng, quá tải: thử lại) và **lỗi vĩnh viễn** (dữ liệu sai: để riêng ngay, khỏi thử 5 lần).
- DLQ mà không có **cảnh báo** thì chỉ là thùng rác. Đặt cảnh báo khi nó có dù chỉ một message.
- Lưu kèm nội dung gốc, lỗi gì, lỗi lúc nào. Không có thì ba ngày sau chịu thua.

### Khi database chết

Lúc đó **mọi** message đều lỗi. Đẩy hết vào DLQ là thảm họa. Gặp nhiều lỗi liên tiếp thì **dừng đọc** và chờ, dùng circuit breaker (chủ đề 21).

### Thứ tự

Đưa message 20 của đơn hàng A sang DLQ rồi xử lý tiếp message 21 cũng của A, có thể sai thứ tự. Cần chặt chẽ thì để riêng luôn mọi message sau của A.

### Câu hỏi phỏng vấn hay gặp

- Poison message là gì? Xử lý thế nào?
- Message đã vào DLQ thì làm gì tiếp?

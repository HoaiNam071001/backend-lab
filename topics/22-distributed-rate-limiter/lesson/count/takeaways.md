### Cần nhớ

- Đọc, tính, rồi ghi qua mạng **luôn** có khoảng trống. Cùng một lỗi với lost update ở chủ đề 5.
- Trên Redis: ưu tiên một lệnh có sẵn (`INCR`, `SET NX`), không đủ thì Lua script.

### Redis chết thì sao?

Phải chọn trước: **cho qua hết** (khách không bị ảnh hưởng, nhưng mất bảo vệ) hay **chặn hết** (an toàn, nhưng API của bạn chết theo Redis). Phần lớn API chọn cho qua, kèm một giới hạn lỏng trong RAM của từng server.

### Trả lời cho khách tử tế

HTTP `429 Too Many Requests`, kèm header `Retry-After`. Không có nó, client sẽ thử lại ngay lập tức và làm mọi thứ tệ hơn.

### Câu hỏi phỏng vấn hay gặp

- Thiết kế rate limiter cho 100 server.
- Mỗi request thêm một vòng tới Redis. Giảm thế nào? (Lấy trước một lô lượt, ví dụ 10 lượt một lần.)

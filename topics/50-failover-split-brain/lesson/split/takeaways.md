### Cần nhớ

- Không thể phân biệt "chết" với "mất liên lạc". Mọi thiết kế phải đúng trong **cả hai** trường hợp.
- Cần số máy **lẻ**, ít nhất 3. Hai máy thì không ai có đa số: hoặc cả hai cùng dừng, hoặc cả hai cùng chạy.
- 3 máy chịu được 1 máy chết, 5 máy chịu được 2.

### Chuyện có thật

Tháng 10/2018, GitHub mất kết nối giữa hai trung tâm dữ liệu trong **43 giây**. Hệ thống tự chuyển máy chính sang bờ bên kia, trong khi bờ bên này còn những lần ghi chưa chép qua. Họ mất hơn **24 giờ** để dọn dẹp.

### Trong dự án thật

- Dùng **Patroni** (cần etcd hoặc Consul để bầu), hoặc database thuê có sẵn chuyển máy.
- Máy cũ sống lại phải bị **chặn** trước khi máy mới nhận ghi. Từ chuyên môn là fencing (chủ đề 27).
- Hỏi nhà cung cấp: "khi chuyển máy, có mất dữ liệu đã COMMIT không?"

### Tự làm thêm với Docker

`make up-chaos` bật Toxiproxy, cho phép cắt mạng giữa ứng dụng và Postgres để xem code của bạn phản ứng thế nào.

### Câu hỏi phỏng vấn hay gặp

- Split-brain là gì? Phòng thế nào?
- Vì sao cần số máy lẻ?

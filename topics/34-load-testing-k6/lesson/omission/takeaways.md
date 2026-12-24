### Cần nhớ

- Đo hệ thống có người dùng tự tới (web, API): dùng **vòng mở**.
- Vòng kín chỉ đúng khi số client cố định và thật sự chờ nhau, ví dụ 10 worker đọc queue.
- Nhìn p99 và **lâu nhất**. Trung bình thì giấu mọi thứ.

### Vì sao p99 quan trọng hơn bạn nghĩ

Một trang gọi 50 API. Mỗi cái có 1% cơ hội bị chậm. Khả năng trang đó dính ít nhất một cái chậm là 1 − 0,99⁵⁰ = **39%**. "1% hiếm hoi" là chuyện của gần một nửa số lần tải trang.

### Đừng lấy trung bình của p99

Mười server, mỗi cái có một p99. Lấy trung bình mười số đó ra một con số **không có nghĩa gì**. Phải gộp dữ liệu gốc (histogram) rồi mới tính.

### Câu hỏi phỏng vấn hay gặp

- Coordinated omission là gì?
- `constant-vus` và `constant-arrival-rate` trong k6 khác nhau thế nào?

### Nhịp tim dùng được cho cả job định kỳ

Job sao lưu mỗi đêm: thành công thì gửi một ping. Sáng ra không có ping là báo động. [GitLab 2017](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/) tới lúc cần khôi phục mới biết các cơ chế sao lưu đều không hoạt động, và cảnh báo thì không tới được ai.

### Đừng quên khâu cuối

Luật kêu mà tin nhắn không tới nơi thì vẫn là im lặng. Mỗi tuần **bắn thử một cảnh báo thật**, đi hết đường tới điện thoại người trực.

### Ít mà đúng

Cảnh báo kêu suốt ngày thì người ta tắt tiếng, và lại thành im lặng. Chỉ gọi người dậy khi **khách hàng đang bị ảnh hưởng** và **có việc phải làm ngay**. Còn lại thì gửi vào kênh để sáng xem.

### Câu hỏi phỏng vấn hay gặp

- Ai giám sát hệ thống giám sát?
- Làm sao biết một cron job đã **không** chạy?
- Vì sao "không có dữ liệu" phải được xử lý riêng, khác với "bằng 0"?

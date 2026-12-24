### Cần nhớ

- Mọi TTL đều nên có chút ngẫu nhiên. Đặt sẵn trong hàm `cache.Set` dùng chung, đừng trông vào trí nhớ.
- Cùng một ý với jitter khi thử lại ở chủ đề 20: **máy móc làm việc cùng nhịp thì cộng hưởng**.

### Cùng họ hàng

- Cron của mọi server chạy đúng 0 giờ
- Mọi client kết nối lại cùng lúc khi server khởi động lại
- Mọi token hết hạn cùng lúc vì được cấp cùng lúc

Cách sửa đều là lệch nhau một chút.

### Câu hỏi phỏng vấn hay gặp

- Database cứ 5 phút lại tăng tải một lần. Bạn nghi điều gì?

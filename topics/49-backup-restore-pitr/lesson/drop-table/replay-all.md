Có bản chụp và có WAL. Khôi phục, để Postgres chạy lại hết WAL.

👉 Mất **14.500 đơn**. Dòng cuối cùng trong WAL chính là `DROP TABLE`, và nó cũng được chạy lại.

Đây là lỗi rất người: đang hoảng, làm theo hướng dẫn trên mạng, quên đặt điểm dừng. Xong phải làm lại từ đầu, và mất thêm một giờ.

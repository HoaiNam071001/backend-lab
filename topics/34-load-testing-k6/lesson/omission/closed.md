Mỗi "người dùng ảo" gửi một request, chờ xong mới gửi cái tiếp theo. Kiểu này gọi là **vòng kín** (closed loop), và là mặc định của rất nhiều công cụ.

👉 p99 = **1 ms**. Chỉ ghi nhận **1** request chậm trong 1.801 cái.

Nó cũng chỉ gửi 1.801 thay vì 2.000. Tổng số request **thấp hơn dự kiến** là dấu hiệu để nhận ra.

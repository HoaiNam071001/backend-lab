Nhìn ba cột cùng lúc:

- **Xong kịp hạn**: 278, 788, 791. Cùng số worker, cùng thời gian, khác nhau gần 3 lần.
- **Độ trễ p99**: 1.548 ms so với khoảng 125 ms.
- **Xong trễ (công cốc)**: chỉ bản không giới hạn có.

Đặt **Request đến mỗi giây** = 400 (thấp hơn sức xử lý) rồi chạy lại: cả ba đều tốt, hàng đợi gần như rỗng. Hàng đợi chỉ giúp qua những đợt tăng **ngắn**. Quá tải kéo dài thì hàng dài mấy cũng đầy.

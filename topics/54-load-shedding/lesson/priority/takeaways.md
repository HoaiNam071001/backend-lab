### Chia mức quan trọng

| Mức | Ví dụ | Khi quá tải |
|---|---|---|
| Sống còn | Thanh toán, đăng nhập | Bỏ sau cùng |
| Bình thường | Xem sản phẩm, tìm kiếm | Bỏ khi rất căng |
| Có thì tốt | Gợi ý, đếm lượt xem | Bỏ sớm |
| Làm lúc nào cũng được | Thống kê, đồng bộ ngầm, crawler | Bỏ đầu tiên |

### Cần nhớ

- Quyết định mức quan trọng **trước** khi có sự cố, cùng với đội kinh doanh.
- Nơi gọi gắn nhãn, và nhãn phải đi theo suốt chuỗi. Nhưng đừng tin nhãn từ bên ngoài, ai cũng sẽ tự nhận là quan trọng.
- Health check phải ở mức cao nhất. Bỏ health check thì load balancer tưởng máy chết và rút nó ra, làm các máy khác càng quá tải (bài tiếp theo).

### Câu hỏi phỏng vấn hay gặp

- Hệ thống quá tải gấp đôi, bạn quyết định bỏ gì?
- Hàng đợi ưu tiên có nguy cơ gì?

### Cần nhớ

- Đo **goodput**, đừng chỉ đo thông lượng.
- Truyền deadline đi khắp chuỗi gọi (chủ đề 16). Dịch vụ thứ ba cũng nên biết client ngoài cùng đã đi.
- Kết hợp với hàng đợi có giới hạn (chủ đề 14). Hàng quá dài thì tốn RAM, dù có bỏ bớt.

### Câu hỏi phỏng vấn hay gặp

- CPU 100%, thông lượng cao, mà khách toàn báo lỗi. Bạn nghi điều gì?
- Vì sao LIFO đôi khi tốt hơn FIFO?

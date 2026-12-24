Nhớ **giờ của từng request**. Có request mới thì bỏ những cái cũ hơn 1 giây, rồi đếm số còn lại.

👉 Giây đông nhất đúng **100**. Chính xác tuyệt đối.

Cái giá: phải nhớ tới **100 con số** cho mỗi khách. Giới hạn 10.000 mà có 1 triệu khách thì tốn hàng chục GB. Trên Redis, cách này dùng sorted set.

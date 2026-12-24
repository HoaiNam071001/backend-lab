Ghi database xong rồi mới xóa cache. Đây là cách **phổ biến nhất**, tên là **cache-aside**.

👉 Còn **446 lần**. Tốt hơn hẳn, nhưng chưa phải 0.

Phải đủ xui mới gặp: người xem đọc database **trước** khi sửa, rồi khựng lại, và cất vào cache **sau** khi xóa. Bài này cố tình cho mọi người chen nhau trong vài chục mili giây, nên tỉ lệ cao hơn ngoài đời rất nhiều. Phần lớn hệ thống chấp nhận rủi ro này, miễn là key **có hạn**.

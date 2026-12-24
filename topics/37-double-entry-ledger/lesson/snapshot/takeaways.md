### Các cách khác

| Cách | Hợp khi |
|---|---|
| Cập nhật cột số dư trong **cùng transaction** với bút toán | Tài khoản không quá nóng. Đơn giản nhất, đọc nhanh nhất |
| Chụp định kỳ (bài này) | Tài khoản nóng, nhiều người ghi cùng lúc (chủ đề 08) |
| Chỉ chụp tới **hôm qua** | Đủ cho đa số hệ thống: không transaction nào mở từ hôm qua tới giờ. Nên đặt giới hạn thời gian transaction để chắc chắn điều đó |

### Luôn có đối soát

Mỗi đêm chạy câu cộng từ đầu và so với số chụp. Lệch một đồng là báo động. Số chụp là thứ **tính lại được**, nên sai thì sửa được, miễn là phát hiện.

### Câu hỏi phỏng vấn hay gặp

- Sổ cái hàng trăm triệu dòng, làm sao đọc số dư nhanh?
- Vì sao "lấy các dòng có id > lần trước" có thể bỏ sót dòng?

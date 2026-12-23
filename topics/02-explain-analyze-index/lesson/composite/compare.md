Bấm **Chạy tất cả** rồi nhìn cột **Trang phải đọc**. Lần đo mẫu với 200.000 dòng:

| Cách | Trang |
|---|---|
| Không index | 3.637 |
| (created_at, user_id) | 189 |
| (user_id, created_at) | 23 |
| Thêm INCLUDE (total) | 4 |

Giờ đổi **Số dòng** thành 1.000.000 và chạy lại. Hai bản đầu tăng theo cỡ bảng, hai bản sau gần như đứng yên. Đó mới là ý nghĩa thật của index đúng: **không chậm đi khi dữ liệu lớn lên**.

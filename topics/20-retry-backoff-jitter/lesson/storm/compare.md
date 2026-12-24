500 client, server phục vụ được 1.000 mỗi giây, hạn 3 giây:

| Cách | Bỏ cuộc | Tổng request | Đợt đông nhất (10 ms) |
|---|---|---|---|
| Gọi lại ngay | 480 | hơn 900.000 | 3.840 |
| Backoff | 378 | 3.170 | 480 |
| Backoff + jitter | 0 | khoảng 2.500 | khoảng 150 |

Backoff làm **ít đi**. Jitter làm **rải ra**. Cần cả hai.

Giảm **Số client** xuống 20 rồi chạy lại: cách nào cũng ổn. Vì vậy lỗi này không bao giờ thấy ở máy lập trình viên.

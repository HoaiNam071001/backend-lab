Bấm **Chạy tất cả** rồi nhìn hai cột:

- **Thất bại**: chỉ bản giữ connection bị lỗi.
- **Độ trễ p99**: tăng pool thì hết lỗi nhưng p99 vẫn khoảng 330 ms; trả sớm chỉ còn khoảng 118 ms, gần bằng thời gian gọi API.

Cột **Lần phải chờ connection** của bản trả sớm lại **cao nhất**. Không sao cả: mỗi lần chờ chỉ khoảng 1 ms. Số lần chờ không nói lên gì, **thời gian chờ** mới quan trọng.

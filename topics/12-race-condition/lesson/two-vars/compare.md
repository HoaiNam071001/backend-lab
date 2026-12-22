Bấm **Chạy tất cả** rồi để ý ba cột:

- **Lần thấy tổng sai**: chỉ bản hai atomic khác 0.
- **Lần kiểm tra**: mutex rất thấp vì kiểm toán phải chờ khóa. atomic.Pointer cao nhất vì người đọc không bao giờ bị chặn.
- **Giao dịch/giây**: atomic.Pointer ghi chậm hơn vì mỗi lần chuyển tiền phải tạo một struct mới.

Không có cách nào thắng mọi cột. Chọn theo việc nào quan trọng hơn: ghi nhanh hay đọc nhanh.

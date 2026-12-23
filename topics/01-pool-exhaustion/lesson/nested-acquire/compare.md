Bấm **Chạy tất cả**. Bản lỗi thất bại **toàn bộ**, không phải một phần: khi đã kẹt vòng tròn thì không ai thoát được.

Sau đó thử **Số connection trong pool** = 20 và chạy lại bản lỗi. Nó "chạy đúng", nhưng chỉ vì 10 request chưa đủ lấp đầy pool. Tăng request lên 20 thì lỗi quay lại. Tăng pool không sửa được lỗi này.

Nhìn hai cột:

- **Giao dịch thất bại**: chỉ bản đầu có.
- **Thời gian mỗi cặp**: bản chạy lại tốn hơn 1.000 ms, ngang bản lỗi. Khóa đúng thứ tự chỉ khoảng 80 ms.

Một giây đó là `deadlock_timeout`: Postgres chờ 1 giây rồi mới đi kiểm tra vòng tròn, vì việc kiểm tra khá tốn kém và đa số lần chờ khóa đều tự hết.

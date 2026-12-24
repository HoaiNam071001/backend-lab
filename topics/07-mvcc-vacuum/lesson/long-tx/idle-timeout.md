```sql
ALTER ROLE app SET idle_in_transaction_session_timeout = '30s';
```

**Ý tưởng:** không tin là mọi người sẽ nhớ đóng transaction. Ai mở rồi ngồi không quá lâu thì Postgres **tự ngắt kết nối**.

👉 Trong bài đặt 200 ms. Lần đo mẫu: rác dồn lại một lúc, rồi về **0** ngay sau khi transaction bị ngắt. Bảng dừng ở 3 đến 5 lần kích thước ban đầu, vì phần phình trước đó không tự nhỏ lại.

Phía ứng dụng, câu lệnh tiếp theo trên transaction đó sẽ lỗi vì mất kết nối. Như vậy là tốt: lỗi lộ ra đúng chỗ, thay vì DB chậm dần mà không ai hiểu vì sao.

**Đây là lưới an toàn, không phải cách sửa.** Nó không bắt được một câu `SELECT` chạy suốt 3 tiếng, vì câu đó không "ngồi không". Trường hợp ấy dùng thêm `statement_timeout`.

### Client phải làm gì

- Tạo key **một lần cho mỗi ý định**: lúc mở trang thanh toán, không phải lúc bấm nút. Bấm lại vẫn dùng key cũ.
- Dùng UUID ngẫu nhiên. Đừng dùng số tiền hay thời gian làm key.

### Server cần nhớ

- Khóa nên gồm cả người dùng: `(user_id, key)`. Nếu không, hai khách trùng key sẽ thấy kết quả của nhau.
- Đặt hạn cho key (Stripe giữ ít nhất 24 giờ) và xóa định kỳ. Hạn phải dài hơn khoảng thời gian client còn gọi lại.
- Thao tác vốn đã idempotent thì không cần key: `SET status = 'paid'` làm 10 lần vẫn thế.

### Câu hỏi phỏng vấn hay gặp

- Thiết kế API thanh toán để client gọi lại an toàn.
- Vì sao "kiểm tra key rồi mới làm" vẫn trừ tiền hai lần?
- `GET`, `PUT`, `DELETE`, `POST`: cái nào vốn idempotent?

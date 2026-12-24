### Khi nào cần

Bất cứ thứ gì đếm được mà có người sẽ hỏi "vì sao ra số này?": tiền, điểm thưởng, tồn kho, ngày phép.

### Quy tắc

- Tiền là **số nguyên**, tính bằng đơn vị nhỏ nhất. Không dùng `float`: 0,1 + 0,2 ≠ 0,3.
- Tiền vào từ bên ngoài cũng phải có tài khoản đối ứng (ngân hàng, cổng thanh toán). Nhờ vậy tổng **toàn hệ thống** luôn bằng 0.
- Mỗi bút toán kèm idempotency key (chủ đề 19), để gửi lại không thành chuyển hai lần.

### Còn thiếu

Trigger kiểm tra "cân", không kiểm tra "đúng người". Chuyển nhầm sang Cường vẫn cân. Và nó chưa chặn số dư âm: phải khóa tài khoản rồi kiểm tra trong cùng transaction (chủ đề 13).

### Câu hỏi phỏng vấn hay gặp

- Thiết kế database cho ví điện tử?
- Vì sao không chỉ lưu cột `balance`?
- Phát hiện một bút toán sai từ tháng trước thì sửa thế nào?

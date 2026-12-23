- Mọi trạng thái "đang xử lý" đều cần câu trả lời cho câu hỏi: **nếu người xử lý biến mất thì sao?**
- Không có hàng đợi nào đảm bảo "đúng một lần". Thực tế là **ít nhất một lần**, cộng với job idempotent (chủ đề 30).
- Thêm cột `attempts` và dừng sau vài lần, chuyển job sang trạng thái `failed`. Nếu không, một job lỗi vĩnh viễn sẽ giết hết worker này đến worker khác.
- Cảnh báo khi có job `pending` quá lâu. Đây là chỉ số tốt nhất cho sức khỏe của hàng đợi.

**Câu hỏi phỏng vấn:** *"Worker nhận job rồi chết. Hệ thống của bạn xử lý thế nào? Có thể chạy hai lần không?"*

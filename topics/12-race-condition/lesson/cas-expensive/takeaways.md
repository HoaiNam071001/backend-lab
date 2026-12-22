- CAS (và optimistic locking nói chung) giả định **xung đột hiếm**. Xung đột nhiều thì chi phí làm lại vượt chi phí chờ.
- Phép tính càng tốn kém thì càng nên khóa (bi quan) thay vì thử lại (lạc quan).
- Trong database cũng y hệt: `UPDATE ... WHERE version = $old` hợp khi ít người sửa cùng một dòng. Một dòng "nóng" bị nhiều người sửa thì `SELECT ... FOR UPDATE` thường tốt hơn (chủ đề 08, 13).
- Nếu buộc phải chịu tranh chấp cao, cách mạnh hơn là **chia nhỏ** dữ liệu để bớt tranh nhau: mỗi nhân một bộ đếm riêng rồi cộng lại khi đọc.

**Câu hỏi phỏng vấn:** *"Optimistic hay pessimistic locking, chọn thế nào?"* Trả lời theo hai yếu tố: tần suất xung đột và chi phí làm lại.

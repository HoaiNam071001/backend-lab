- Atomic bảo vệ **một** biến. Nhiều biến phải khớp nhau thì cần khóa bao cả nhóm, hoặc gom thành một struct và đổi con trỏ.
- Test chỉ kiểm tra trạng thái cuối sẽ **không bắt được** lỗi này. Phải có người đọc chạy song song trong lúc ghi.
- Trong database, đây chính là lý do cần **transaction**: trừ A và cộng B phải cùng commit (chủ đề 05, 37).

**Câu hỏi phỏng vấn:** *"Hai biến, mỗi biến đều dùng atomic thì code có thread-safe không?"* Trả lời: không, nếu có bất biến nối giữa hai biến.

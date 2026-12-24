### Kiểm tra gì trước khi nhận

- Đúng định dạng, đủ trường.
- **Kích thước**: có trần, và so với bản trước. Bỗng dưng gấp đôi là đáng ngờ dù chưa vượt trần.
- **Không rỗng**. File rỗng thường hợp lệ về định dạng, và nguy hiểm không kém.

Kiểm tra ở **cả hai đầu**: nơi sinh file (để không phát tán) và nơi nạp (vì không tin ai).

### Chưa có bản tốt nào thì sao?

Phải chọn trước, theo từng tính năng:

| | Nghĩa là | Hợp với |
|---|---|---|
| **Fail-open** | Bỏ qua tính năng, cho đi tiếp | Chặn bot, gợi ý, thống kê |
| **Fail-closed** | Từ chối | Phân quyền, thanh toán |

Module chặn bot hỏng mà kéo sập cả trang web là đã chọn fail-closed **mà không biết mình đã chọn**.

### Câu hỏi phỏng vấn hay gặp

- Cấu hình khác code ở đâu mà hay gây sự cố lớn hơn? (Phát tán khắp nơi trong vài giây, thường không qua review, test hay deploy từng đợt.)
- Tính năng nào của bạn nên fail-open, tính năng nào fail-closed?

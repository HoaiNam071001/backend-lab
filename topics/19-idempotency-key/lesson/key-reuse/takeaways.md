### Trả mã lỗi nào

| Tình huống | Mã hay dùng |
|---|---|
| Cùng key, lần đầu đã xong | Mã và nội dung **y như lần đầu** |
| Cùng key, khác nội dung | `422` |
| Cùng key, lần đầu đang xử lý | `409`, client chờ rồi gọi lại |
| Thiếu key ở API bắt buộc | `400` |

### Cần nhớ

- Lưu lại cả câu trả lời **lỗi** nếu lỗi đó là kết luận cuối cùng (thẻ hết hạn). Đừng lưu lỗi tạm thời (DB mất kết nối), nếu không client gọi lại mãi vẫn nhận lỗi cũ.

### Câu hỏi phỏng vấn hay gặp

- Client dùng lại key cho một request khác, server nên làm gì?
- Có nên lưu cả câu trả lời lỗi không?

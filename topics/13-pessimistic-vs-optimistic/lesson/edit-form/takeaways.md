- Có **con người** ở giữa đọc và ghi thì dùng optimistic lock.
- API cập nhật nên nhận `version` hoặc `If-Match` ngay từ đầu. Thêm sau rất khó vì client cũ không gửi.
- `PATCH` chỉ gửi phần thay đổi giảm được phần lớn xung đột giả.
- Nhiều người gõ cùng lúc như Google Docs là bài toán khác, cần CRDT hoặc OT.

**Câu hỏi phỏng vấn:** *"Hai admin cùng sửa một sản phẩm, một người mất dữ liệu. Bạn sửa API thế nào?"*

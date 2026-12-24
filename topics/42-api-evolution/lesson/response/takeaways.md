### Sửa gì thì an toàn

| Thay đổi | An toàn? |
|---|---|
| Thêm trường vào câu trả lời | Có |
| Thêm tham số **không bắt buộc** | Có |
| Bỏ, đổi tên, đổi kiểu một trường | **Không** |
| Thêm tham số bắt buộc | **Không** |
| Thêm giá trị mới cho một trường kiểu liệt kê (`status`) | **Tùy**: app cũ có biết xử lý giá trị lạ không? |
| Đổi ý nghĩa mà giữ nguyên tên (đồng thành nghìn đồng) | **Không**, và không công cụ nào bắt được |

### Chọn cách nào

1. Thêm trường, nếu làm được.
2. Phiên bản, khi thay đổi lớn. `/v2/...` trên URL dễ thấy và dễ cache hơn, header thì gọn hơn. Chọn một rồi giữ nguyên.
3. Dù cách nào cũng cần kế hoạch **khai tử** bản cũ: báo trước, đo lượng dùng, rồi mới tắt.

### Câu hỏi phỏng vấn hay gặp

- Kể một thay đổi API trông vô hại mà làm hỏng client.
- Khi nào thì được xóa một trường cũ?
- Bạn viết client: làm sao để server thêm trường, thêm trạng thái mà app không chết?

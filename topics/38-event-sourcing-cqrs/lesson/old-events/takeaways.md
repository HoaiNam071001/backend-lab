### Cần nhớ

- Ghi số phiên bản vào mỗi sự kiện **từ ngày đầu tiên**.
- Không sửa sự kiện cũ. Nâng cấp lúc đọc.
- Đừng đổi ý nghĩa của một trường. Đặt tên có đơn vị: `amount_vnd`, `duration_ms`.
- Giữ vài sự kiện thật của mỗi phiên bản làm dữ liệu test.

### Muốn xóa dữ liệu cá nhân thì sao?

Luật bắt xóa, mà sự kiện thì không sửa được. Hai cách hay dùng: để thông tin cá nhân ở **bảng khác**, sự kiện chỉ giữ id. Hoặc mã hóa bằng khóa riêng của từng người, cần xóa thì **hủy khóa**.

### Khi nào đáng dùng event sourcing?

| Nên | Không nên |
|---|---|
| Tiền, kho, bảo hiểm: phải giải thích được từng con số | Trang quản trị thêm sửa xóa thông thường |
| Hay cần hỏi "lúc 9 giờ hôm qua thì thế nào" | Chỉ cần biết ai sửa gì: một bảng audit log là đủ |
| Nhiều nơi cần đọc cùng dữ liệu theo nhiều kiểu | Nhóm chưa ai từng vận hành nó |

Có thể chỉ dùng cho **một phần** của hệ thống. Sổ cái dùng sự kiện, còn hồ sơ người dùng cứ là một bảng bình thường.

### Câu hỏi phỏng vấn hay gặp

- Đổi cấu trúc sự kiện khi đã có hàng triệu sự kiện cũ thế nào?
- Khi nào bạn khuyên **không** dùng event sourcing?

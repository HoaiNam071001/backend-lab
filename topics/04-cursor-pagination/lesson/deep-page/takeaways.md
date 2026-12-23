### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Cuộn vô hạn, "xem thêm", API công khai, xuất dữ liệu | Cursor |
| Trang quản trị, ít dữ liệu, cần nút "trang 5" | `OFFSET`, nhớ giới hạn số trang tối đa |
| Bảng lớn mà vẫn cần tới một mốc | Cho lọc theo ngày rồi dùng cursor |

### Cần nhớ

- Cursor phải có cột **duy nhất** ở cuối (thường là `id`).
- Các cột trong cặp so sánh phải cùng chiều sắp xếp. `created_at DESC, id ASC` thì không dùng được cách so sánh cả cặp.
- `SELECT count(*)` để hiện "trang 1 / 15.000" cũng chậm trên bảng lớn. Hãy lấy 21 dòng, có dòng thứ 21 thì hiện nút "Tiếp".

### Câu hỏi phỏng vấn hay gặp

- Vì sao `OFFSET` lớn lại chậm dù đã có index?
- Thiết kế API phân trang cho bảng 10 triệu dòng. Cursor chứa gì?

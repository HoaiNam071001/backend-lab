### Chọn cách nào

| Dữ liệu | Dùng |
|---|---|
| Một con số hoặc cờ | `atomic.Int64`, `atomic.Bool` |
| Cả khối, đọc nhiều ghi hiếm | `atomic.Pointer`, thay cả bản |
| Nhiều trường, sửa từng phần | `Mutex` |
| `map` dùng chung | `Mutex` hoặc `RWMutex` (ghi đồng thời vào map là sập chương trình) |

### Cần nhớ

- Một dòng code không có nghĩa là một thao tác.
- Đừng thay mutex bằng atomic chỉ vì "nhanh hơn". Đo trước đã.

### Câu hỏi phỏng vấn hay gặp

- Nạp lại cấu hình lúc đang chạy mà không khóa người đọc, làm thế nào?
- `RWMutex` lúc nào chậm hơn `Mutex`?
- Vì sao gán một biến `string` dùng chung mà không đồng bộ có thể làm sập chương trình?

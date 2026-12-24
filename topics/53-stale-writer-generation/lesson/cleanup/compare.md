| Cách | DNS trả lời | Người trực quay về bản 1 |
|---|---|---|
| Đọc trước, xóa sau | **Rỗng** | "Thành công", rồi hỏng |
| Chỉ job khóa | **Rỗng** | "Thành công", rồi hỏng |
| Cả hai bên khóa | 10.0.0.5 | Được báo là không còn |
| Khóa ngoại | 10.0.0.1 | Thành công |

Cách thứ hai đáng nhớ nhất: có transaction, có `FOR UPDATE`, đọc qua thì thấy đúng, mà vẫn sai. Với loại lỗi này, chỉ có test chạy song song thật mới thuyết phục được.

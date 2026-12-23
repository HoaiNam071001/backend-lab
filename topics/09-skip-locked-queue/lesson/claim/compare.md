| Cột | Ý nghĩa |
|---|---|
| Job bị chạy trùng | Chỉ bản SELECT rồi UPDATE bị |
| Job chạy cùng lúc | `FOR UPDATE` luôn là 1, hai bản sau bằng số worker |
| Thời gian | `FOR UPDATE` khoảng 925 ms, hai bản sau 126 đến 182 ms |

Tăng **Số worker** lên 16: bản `FOR UPDATE` không nhanh thêm chút nào. Khi thêm máy mà không nhanh hơn, hãy tìm xem mọi người đang chờ chung thứ gì.

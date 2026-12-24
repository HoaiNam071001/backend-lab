| Cách | Đổi số được | Mất trường mới | Phải sửa ở đâu |
|---|---|---|---|
| `PUT` thay cả bản ghi | 200 | 120 | |
| Không gửi thì giữ nguyên | 200 | 0 | Server |
| `PATCH` | 200 | 0 | Cả client |

Đã lỡ có app cũ dùng `PUT`: làm cách 2 ngay. API mới: làm cách 3.

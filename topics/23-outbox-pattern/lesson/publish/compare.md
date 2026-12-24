| Cách | Không được báo | Báo đơn không có thật | Trùng |
|---|---|---|---|
| COMMIT rồi gửi | 10 | 0 | 0 |
| Gửi rồi COMMIT | 0 | 14 | 0 |
| Outbox | 0 | 0 | 40 |

Outbox đổi hai lỗi **không sửa được** lấy một lỗi **sửa được**: bên nhận chỉ cần bỏ qua cái trùng (chủ đề 24).

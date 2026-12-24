```sql
DELETE FROM logs WHERE created_at < '2025-02-01';
```

👉 Bấm **Chạy**. Với 600.000 dòng thì chỉ mất 24 ms, trông rất ổn. Nhưng nhìn các ô còn lại: VACUUM phải dọn thêm 105 ms, và **đĩa trả lại 0 MB**.

Giờ đổi **Tổng số dòng** thành 3.000.000 rồi chạy lại. Lần đo mẫu: 697 ms, **51 MB WAL** để xóa 48 MB dữ liệu, đĩa vẫn trả lại 0.

WAL là nhật ký mà Postgres ghi trước mọi thay đổi. Nó phải được gửi sang mọi replica và lưu vào backup. Xóa 100 GB log bằng `DELETE` là đẩy thêm cỡ 100 GB qua đường đó, và replica sẽ bị trễ (chủ đề 41).

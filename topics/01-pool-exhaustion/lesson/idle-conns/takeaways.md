### Bảng tra nhanh

| Ý nghĩa | `database/sql` | `pgxpool` | Gợi ý |
|---|---|---|---|
| Tối đa bao nhiêu | `SetMaxOpenConns` (mặc định không giới hạn) | `MaxConns` (mặc định bằng số CPU, ít nhất 4) | Luôn đặt rõ ràng |
| Giữ bao nhiêu cái rảnh | `SetMaxIdleConns` (mặc định 2) | Không cần, giữ tới khi hết `MaxConnIdleTime` | Bằng số tối đa |
| Rảnh bao lâu thì đóng | `SetConnMaxIdleTime` | `MaxConnIdleTime` | 5 đến 30 phút |
| Sống tối đa bao lâu | `SetConnMaxLifetime` | `MaxConnLifetime` | 30 đến 60 phút |

- Tổng của mọi instance phải nhỏ hơn `max_connections` của Postgres, chừa vài cái để bạn còn vào được lúc có sự cố.
- `pgxpool` không có lỗi của bài này vì nó không đóng connection rảnh ngay.

**Câu hỏi phỏng vấn:** *"ConnMaxLifetime để làm gì, sao không giữ connection mãi mãi?"*

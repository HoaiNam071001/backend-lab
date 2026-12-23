### Hai loại advisory lock

| Hàm | Nhả khi | Lưu ý |
|---|---|---|
| `pg_try_advisory_xact_lock` | Hết transaction | An toàn, nên dùng |
| `pg_try_advisory_lock` | Gọi `pg_advisory_unlock`, hoặc đóng kết nối | **Nguy hiểm với connection pool**: lấy khóa ở connection này, lệnh nhả lại chạy ở connection khác, khóa kẹt mãi. Cũng không dùng được với PgBouncer ở chế độ transaction |

### Cần nhớ

- Khóa trả lời câu hỏi "có ai **đang** làm không". Bản ghi trả lời "đã **làm** chưa". Đừng lẫn hai câu hỏi.
- Mỗi loại việc một con số khóa riêng, khai báo tập trung một chỗ để không trùng.
- Chạy trên Kubernetes thì CronJob là lựa chọn khác, nhưng tài liệu của nó cũng nói rõ: đôi khi có thể tạo hai job, nên job vẫn phải idempotent.

**Câu hỏi phỏng vấn:** *"Service chạy 3 instance, làm sao để cron chỉ chạy một lần? Cách của bạn hỏng khi nào?"*

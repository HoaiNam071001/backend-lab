### Các lệnh có bản không chặn

| Việc | Cách không chặn |
|---|---|
| Tạo index | `CREATE INDEX CONCURRENTLY` |
| Xóa index | `DROP INDEX CONCURRENTLY` |
| Dựng lại index bị phình | `REINDEX INDEX CONCURRENTLY` |
| Thêm khóa ngoại | `ADD CONSTRAINT ... NOT VALID`, rồi `VALIDATE CONSTRAINT` |
| Thêm ràng buộc duy nhất | Tạo unique index `CONCURRENTLY`, rồi `ADD CONSTRAINT ... USING INDEX` |

### Cần nhớ

- Nhiều công cụ migration bọc mỗi file trong một transaction. Phải tắt điều đó cho file có `CONCURRENTLY`.
- Tạo index lúc vắng khách vẫn tốt hơn, vì nó tốn đĩa và CPU.

### Câu hỏi phỏng vấn hay gặp

- `CONCURRENTLY` làm gì khác, và phải trả giá gì?
- Index `INVALID` sinh ra thế nào, xử lý ra sao?

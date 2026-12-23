### Cần nhớ

1. Giới hạn của service = số connection ÷ thời gian giữ. Giảm thời gian giữ hiệu quả hơn tăng số connection.
2. Không gọi mạng trong transaction.
3. Luôn truyền `ctx` có timeout khi gọi DB. Không có timeout thì request treo mãi khi pool cạn.
4. Theo dõi pool: `pool.Stat()` của pgx, hoặc `db.Stats().WaitDuration` của `database/sql`. Thời gian chờ tăng là dấu hiệu sớm nhất.

### Lỗi khác cũng làm cạn pool

- Quên `rows.Close()` hoặc thoát vòng lặp sớm: connection không bao giờ được trả.
- Quên `Rollback` ở nhánh lỗi. Viết `defer tx.Rollback(ctx)` ngay sau `Begin`.

### Câu hỏi phỏng vấn hay gặp

- API timeout hàng loạt nhưng DB rảnh, bạn kiểm tra gì trước?
- Vì sao không đặt pool thật lớn cho chắc?
- 20 instance, `max_connections = 100`, mỗi instance nên để pool bao nhiêu? Khi nào cần PgBouncer?

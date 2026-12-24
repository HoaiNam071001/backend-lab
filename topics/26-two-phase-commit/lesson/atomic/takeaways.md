### Cần nhớ

- Pha 1 hỏi, pha 2 ra lệnh. Ở giữa là **quyết định được ghi xuống đĩa**.
- Đã `PREPARE` thì không được tự ý hủy. Phải hỏi người điều phối.
- `max_prepared_transactions` của Postgres mặc định là **0**, tức là tắt. Repo này bật 20 trong `docker-compose.yml`.

### Tìm transaction bị bỏ quên

```sql
SELECT gid, prepared, now() - prepared AS treo_bao_lau
FROM pg_prepared_xacts ORDER BY prepared;
```

Đã bật tính năng này thì phải có cảnh báo cho câu trên. Một transaction treo sẽ giữ khóa và chặn VACUUM mãi mãi, kể cả sau khi khởi động lại. Xem chủ đề 7 và 48.

### 2PC có ở đâu?

Thường là **bên trong** hệ thống khác: giao dịch của Kafka, database phân tán như Spanner hay CockroachDB. Chúng thêm nhiều bản sao cho người điều phối để nó khó chết. Trong code ứng dụng thì hiếm, bài sau cho thấy vì sao.

### Câu hỏi phỏng vấn hay gặp

- Người điều phối chết sau khi mọi bên đã PREPARE thì sao?
- Vì sao không được tự hủy một transaction đã PREPARE?

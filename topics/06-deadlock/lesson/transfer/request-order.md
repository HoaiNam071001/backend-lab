```go
tx.Exec(ctx, "UPDATE accounts SET balance = balance - 10 WHERE id = $1", from)
// ... logic nghiệp vụ ...
tx.Exec(ctx, "UPDATE accounts SET balance = balance + 10 WHERE id = $1", to)
```

**Vì sao sai:** thứ tự khóa phụ thuộc vào **người dùng gửi gì**. Giao dịch 1→2 khóa dòng 1 trước, giao dịch 2→1 khóa dòng 2 trước.

👉 Bấm **Chạy** rồi mở nhật ký. Postgres nói rất rõ ai chờ ai:

```
deadlock detected
Process 34072 waits for ShareLock on transaction 2846; blocked by process 32432.
Process 32432 waits for ShareLock on transaction 2845; blocked by process 34072.
```

Đọc như một câu chuyện: 34072 chờ 32432, còn 32432 lại chờ 34072. Log của server (`docker logs lab-postgres`) còn in thêm **câu SQL** của từng bên, đủ để tìm ra hai đoạn code gây lỗi.

Lần đo mẫu: 3 cặp giao dịch thì 3 giao dịch thất bại, mỗi cặp mất hơn **1 giây**.

```sql
SELECT balance FROM accounts WHERE id = 1 FOR UPDATE;
```

Vừa đọc vừa **khóa dòng**. B phải đứng chờ tới khi A commit, rồi đọc được 110.

👉 Sai 0 vòng, không có lỗi nào, không cần thử lại. Đổi lại B phải **chờ**.

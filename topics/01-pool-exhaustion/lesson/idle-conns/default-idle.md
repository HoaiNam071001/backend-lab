```go
db.SetMaxOpenConns(10)
// quên SetMaxIdleConns: mặc định là 2
```

👉 Bấm **Chạy**. Lần đo mẫu, 20 đợt: mở **162 connection** thay vì 10.

Mỗi connection của Postgres là một **tiến trình** hệ điều hành riêng, nên mở và đóng liên tục tốn CPU của DB chứ không chỉ của app.

**Dấu hiệu:** `db.Stats().MaxIdleClosed` tăng liên tục.

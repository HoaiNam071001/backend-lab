```go
pool.QueryRow(ctx, "SELECT id FROM jobs WHERE status = 'pending' ORDER BY id LIMIT 1").Scan(&id)
// worker khác cũng đang đọc được id này
pool.Exec(ctx, "UPDATE jobs SET status = 'running' WHERE id = $1", id)
run(id)
```

**Vì sao sai:** đọc và đánh dấu là hai bước, có khe hở ở giữa.

👉 Bấm **Chạy**. Lần đo mẫu: 80 job nhưng có **178 lượt chạy**, 54 job bị chạy trùng.

Bọc hai câu này trong transaction cũng **không** sửa được, vì `SELECT` thường không khóa gì cả.

```go
// 1. lấy khóa, không được thì thôi
tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(9001)").Scan(&got)
// 2. TRONG khóa: hôm nay đã gửi chưa?
tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM report_runs WHERE day = $1)", today).Scan(&done)
if done { return nil }
sendDailyReport()
// 3. ghi lại là đã gửi
tx.Exec(ctx, "INSERT INTO report_runs (day) VALUES ($1)", today)
```

**Ý tưởng:** khóa lo chuyện "không làm cùng lúc", bảng `report_runs` lo chuyện "đã làm chưa". Cần cả hai.

| Ưu | Nhược |
|---|---|
| Instance chết giữa chừng thì transaction hoàn tác, instance tới sau làm lại | Giữ transaction suốt lúc gửi |
| Biết được ngày nào đã gửi, lúc nào | Gửi xong mà chết trước khi commit thì vẫn có thể gửi lại |

**Dùng khi:** việc phải làm cho bằng được, làm lại vẫn chấp nhận được.

```go
tag, _ := pool.Exec(ctx,
    "INSERT INTO report_runs (day) VALUES ($1) ON CONFLICT DO NOTHING", today)
if tag.RowsAffected() == 0 {
    return nil      // có người ghi tên trước rồi
}
sendDailyReport()
```

**Ý tưởng:** không cần khóa. Khóa chính `day` chỉ cho **một** người chèn được. Ai ghi tên trước thì làm.

| Ưu | Nhược |
|---|---|
| Đơn giản nhất, không giữ transaction | Ghi tên xong rồi chết thì **hôm đó không ai gửi** |

So hai cách sửa, khác nhau ở chỗ hỏng khi có sự cố:

- Ghi tên trước, làm sau: có thể **không gửi** (tối đa một lần).
- Làm trước, ghi tên sau: có thể **gửi hai lần** (ít nhất một lần).

Không có cách nào tránh được cả hai. Hãy chọn theo việc cần làm: gửi thông báo nhắc nhở thì thà sót, tạo hóa đơn thì thà lặp rồi loại trùng.

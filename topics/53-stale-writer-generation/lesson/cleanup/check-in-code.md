```go
active := db.QueryRow("SELECT generation FROM active")
// ... khựng ...
db.Exec("DELETE FROM plans WHERE generation <= 3 AND generation <> $1", active)
```

👉 Bấm **Chạy**. DNS trả lời `""`. Job đã kiểm tra bản đang dùng, chỉ là câu trả lời **đã cũ** khi nó ra tay.

Cùng một lỗi như bài trước: kiểm tra một lúc, hành động một lúc khác.

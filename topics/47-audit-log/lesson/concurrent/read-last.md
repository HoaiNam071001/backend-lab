```go
prev := queryRow(`SELECT hash FROM chain ORDER BY seq DESC LIMIT 1`)
exec(`INSERT INTO chain (event_id, prev, hash) VALUES ($1, $2, $3)`, id, prev, hash(prev, event))
```

👉 Rẽ nhánh khoảng **150 lần** trên 200 việc. Đặt trong transaction cũng không giúp: ở mức mặc định, hai transaction cùng đọc được một dòng cuối.

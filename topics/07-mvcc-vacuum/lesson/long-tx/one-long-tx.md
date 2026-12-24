```go
tx, _ := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
tx.QueryRow(ctx, "SELECT count(*) FROM accounts").Scan(&n)
callSlowAPI()          // hoặc ghi file, hoặc quên luôn COMMIT
```

👉 Bấm **Chạy** rồi mở nhật ký. VACUUM chạy **30 lần**, mà còn nguyên **150.000 dead tuple** cho 5.000 dòng thật. Bảng to gấp 31 lần, đọc chậm hơn khoảng 10 lần.

Dòng cuối nhật ký chỉ đúng thủ phạm:

```
pid 29268, trạng thái "idle in transaction", giữ snapshot cũ 30 transaction
```

**`idle in transaction`** nghĩa là: đã `BEGIN`, rồi ngồi không. Đây là trạng thái đáng lo nhất trong `pg_stat_activity`.

Các nguồn hay gặp: gọi API bên trong transaction (chủ đề 01), quên `Rollback` ở nhánh lỗi, để cửa sổ psql đang mở `BEGIN` qua đêm, `pg_dump` của một database rất lớn.

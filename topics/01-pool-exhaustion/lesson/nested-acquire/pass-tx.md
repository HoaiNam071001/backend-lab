```go
type Querier interface {          // cả *pgxpool.Pool và pgx.Tx đều có hàm này
    QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func loadPrice(ctx context.Context, q Querier) error { ... }

pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
    return loadPrice(ctx, tx)     // dùng lại connection đang có
})
```

**Ý tưởng:** mỗi request chỉ dùng **một** connection từ đầu đến cuối. Không ai cần cái thứ hai thì không thể chờ vòng tròn.

| Ưu | Nhược |
|---|---|
| Hết hẳn deadlock, với mọi cỡ pool | Hàm repository phải nhận thêm tham số `Querier` |
| Hàm con đọc được dữ liệu transaction vừa ghi | |

Lợi ích thứ hai rất hay bị bỏ qua: nếu hàm con dùng connection khác, nó **không thấy** những gì transaction chưa commit, sinh ra lỗi logic khó hiểu.

**Đây là cách nên dùng mặc định.**

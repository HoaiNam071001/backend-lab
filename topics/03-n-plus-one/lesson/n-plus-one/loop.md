```go
for i := range orders {
    rows, _ := pool.Query(ctx,
        "SELECT name FROM items WHERE order_id = $1", orders[i].ID)
    orders[i].Items, _ = pgx.CollectRows(rows, pgx.RowTo[string])
}
```

👉 Bấm **Chạy**. Lần đo mẫu với độ trễ mạng 1 ms: **101 lượt, khoảng 155 ms**. Đổi **Độ trễ mạng** thành 5 ms (app và DB ở hai vùng khác nhau) rồi chạy lại để thấy nó tệ đi thế nào.

**Cách phát hiện:** đếm query. Thí nghiệm này gắn một *tracer* vào pgx để đếm. Trong dự án thật bạn viết được test như sau:

```go
// tải 5 đơn và 50 đơn: số query phải bằng nhau
if queries(50) > queries(5) {
    t.Error("có N+1")
}
```

Xem `TestQueryCountGrowsOnlyForLoop` trong `experiment_test.go`.

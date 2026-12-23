```go
for page := range batch {          // thứ tự ngẫu nhiên
    tx.Exec(ctx, upsertOne, page)  // khóa dòng này tới hết transaction
}
tx.Commit(ctx)
```

👉 Bấm **Chạy** vài lần: số batch bị hủy mỗi lần một khác. Lần đo mẫu: 2/4 batch bị hủy, mất 200 lượt xem, tốn hơn 2 giây.

Trong nhật ký, vòng tròn có thể gồm **ba hoặc bốn** worker: 1 chờ 2, 2 chờ 3, 3 chờ 1.

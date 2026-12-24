```go
func GetProduct(ctx context.Context, id string) (string, error) {
    if v, ok := cache.Get(id); ok { return v, nil }
    return db.Query(ctx, id)          // ai cần thì tự gọi
}
```

👉 Bấm **Chạy**. 100 request thành **100 query** giống hệt nhau. Không ai nhận sai kết quả, nên lỗi này không lộ ra ở test, chỉ lộ ra ở biểu đồ tải của DB.

```go
func callPrice(ctx context.Context) (Price, error) {
    ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)   // đồng hồ mới
    defer cancel()
    ...
}
```

👉 Bấm **Chạy** và xem nhật ký: user 40 ms, giá 300 ms (hết giờ), tồn kho 40 ms. Tổng khoảng **380 ms**.

Đặt timeout cho từng lời gọi không sai. Sai ở chỗ **không có hạn chung** cho cả request. `ctx` ở đây không có deadline nào từ trên truyền xuống.

```go
recSlots := make(chan struct{}, 10)       // gợi ý chỉ được dùng 10 trong 50 chỗ

select {
case recSlots <- struct{}{}:
    defer func() { <-recSlots }()
    return callRecommend(ctx)
default:
    return fallback()                     // hết phần: hiện trang không có gợi ý
}
```

**Bulkhead** là vách ngăn khoang tàu: thủng một khoang thì nước chỉ vào khoang đó, tàu không chìm.

👉 **100% thanh toán** thành công, p99 **21 ms**, như thể không có sự cố gì. Gợi ý chỉ chiếm được khoảng 10 chỗ.

| Ưu | Nhược |
|---|---|
| Có trần chắc chắn, dù lượng truy cập tăng bao nhiêu | Phải chọn con số cho từng dịch vụ |
| Rất đơn giản | Lúc bình thường, phần dành riêng có thể bỏ phí |

Dạng hay gặp nhất: **connection pool riêng** cho từng dịch vụ hoặc từng loại việc.

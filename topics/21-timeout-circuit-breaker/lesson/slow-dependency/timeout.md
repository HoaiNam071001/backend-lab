```go
ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
defer cancel()
resp, err := recommend.Do(req.WithContext(ctx))
```

👉 Tốt hơn, nhưng vẫn chỉ **61%**. Có timeout rồi, vì sao chưa đủ? Tính thử số chỗ mà gợi ý chiếm:

> 300 request/giây × 0,3 giây chờ = **90 chỗ**, trong khi server có 50

Đổi **Timeout** thành 50 ms rồi chạy lại: 300 × 0,05 = 15 chỗ, thanh toán về **100%**.

Vậy timeout là **bắt buộc**, và phải tính, không phải đặt đại 30 giây. Nhưng dựa hết vào nó thì mong manh: hôm nào lượng truy cập tăng gấp 4, 50 ms cũng lại không đủ.

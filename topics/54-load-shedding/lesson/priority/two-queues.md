```go
r := payments.TryPop()        // luôn hỏi hàng thanh toán trước
if r == nil { r = analytics.Pop() }
```

**Ý tưởng:** hai hàng riêng. Worker rảnh thì lấy thanh toán trước, hết mới lấy thống kê.

👉 **100% thanh toán**, p99 còn **31 ms**, vì không phải đứng sau ai.

| Ưu | Nhược |
|---|---|
| Thanh toán nhanh gần như lúc vắng | Thanh toán đông bất thường thì thống kê **không bao giờ** tới lượt |
| Hai loại không lấn chỗ của nhau | Nhiều code hơn |

Hiện tượng "không bao giờ tới lượt" gọi là **starvation**. Tăng **Phần trăm là thanh toán** lên 60 để thấy: thống kê chỉ còn khoảng 4%, và riêng thanh toán cũng đã quá sức nên chỉ được 84%. Nếu không chấp nhận được, chia theo tỉ lệ: cứ 9 thanh toán thì lấy 1 thống kê.

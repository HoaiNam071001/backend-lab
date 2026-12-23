```go
select {
case queue <- req:                       // còn chỗ: nhận
default:                                 // đầy: từ chối ngay
    w.Header().Set("Retry-After", "1")
    http.Error(w, "đang quá tải", http.StatusServiceUnavailable)
}
```

**Ý tưởng:** quán đông thì treo biển "hết chỗ" ở cửa. Khách biết ngay để đi quán khác, thay vì ngồi chờ rồi đói về.

Lần đo mẫu: từ chối 710, và **788 request xong kịp hạn**, gấp gần 3 lần bản nhận hết. Độ trễ p99 chỉ 123 ms.

**Từ chối bớt lại phục vụ được nhiều hơn**, vì worker không phí công cho việc đã quá hạn.

**Chọn cỡ hàng đợi:** đừng chọn bừa.

> thời gian chờ tối đa = cỡ hàng đợi ÷ tốc độ xử lý = 50 ÷ 500 = 100 ms

👉 Thử đặt **Sức chứa hàng đợi** = 300. Thời gian chờ thành 600 ms, vượt hạn 300 ms, và bản này cũng thất bại.

| Ưu | Nhược |
|---|---|
| Độ trễ ổn định dù quá tải bao nhiêu | Một số khách bị từ chối |
| Bộ nhớ có giới hạn | Client phải biết thử lại đúng cách (chủ đề 20) |

**Dùng khi:** nhận request từ người dùng hoặc service khác qua HTTP, gRPC.

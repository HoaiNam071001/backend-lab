```go
var wg sync.WaitGroup
for range tasks {
    wg.Go(callService)     // không có gì ngăn lại
}
wg.Wait()
```

👉 Bấm **Chạy**. Lần đo mẫu: từ **1.700 đến 2.000 lời gọi cùng lúc** tùy lần chạy, gấp khoảng 35 đến 40 lần sức chịu.

Để ý cột thời gian: bản này xong **nhanh nhất** (11 ms). Đó là vì dịch vụ giả lập ở đây không bao giờ sập. Dịch vụ thật bị dội như vậy sẽ chậm đi hoặc trả lỗi, nên đừng để con số này đánh lừa.

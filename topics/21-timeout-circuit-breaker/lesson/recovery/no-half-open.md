```go
if state == open && time.Since(openedAt) > 200*time.Millisecond {
    state = closed                    // hết giờ phạt: cho tất cả vào lại
}
```

Có breaker, nhưng thiếu một bước: hết thời gian mở là **đóng luôn**.

👉 Số lời gọi giảm từ 1.199 xuống 88, đỡ làm phiền dịch vụ. Nhưng nó vẫn sập lại **6 lần**, vẫn không hồi phục.

Mở nhật ký để thấy nhịp: đóng → tất cả ập vào → sập → mở → đóng → sập. Breaker chỉ làm cho cú đấm **thưa hơn**, không làm nó nhẹ đi.

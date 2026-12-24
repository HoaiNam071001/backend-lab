```go
sem := limiterFor(channelID)          // mỗi kênh tối đa 3 query cùng lúc
select {
case sem <- struct{}{}:
    defer func() { <-sem }()
    return load(ctx)
default:
    return ErrBusy                    // 503 + Retry-After, trả lời ngay
}
```

👉 Kênh khác **100%**, p99 21 ms. Kênh nóng được phục vụ khoảng **19%**, số còn lại nhận câu "đang quá đông" ngay lập tức thay vì chờ 300 ms rồi lỗi.

Đây chính là **bulkhead** (chủ đề 21), chia theo key thay vì theo dịch vụ.

Đổi **Số query cùng lúc cho một kênh**:

| Giới hạn | Kênh nóng được phục vụ | p99 kênh khác |
|---|---|---|
| 1 | 7% | 21 ms |
| 3 | 19% | 21 ms |
| 10 | 56% | 31 ms |

Database có 10 chỗ. Để 10 thì kênh nóng được nhiều nhất, nhưng không còn chừa phần cho ai, và sẽ lộ ra khi có **hai** kênh nóng cùng lúc.

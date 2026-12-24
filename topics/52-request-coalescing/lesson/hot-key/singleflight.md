```go
v, err, _ := group.Do(channelID, func() (any, error) {
    return db.LoadMessages(channelID)
})
```

Ai tới trong lúc query đang chạy thì **đi nhờ** kết quả đó.

👉 2.999 request thành **72 query**. Các kênh khác **100%**, p99 21 ms, như chưa có chuyện gì.

Điều hay nhất: số query **không phụ thuộc** số người. Mỗi query mất 20 ms thì một key chỉ tốn tối đa 50 query mỗi giây. Thử 5.000 request/giây: vẫn 72 query.

Chi tiết về singleflight, và cái bẫy khi dùng `ctx` của người đầu tiên, ở chủ đề 17.

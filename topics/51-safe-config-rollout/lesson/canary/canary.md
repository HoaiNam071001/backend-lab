```go
for _, pct := range []int{1, 10, 50, 100} {
    apply(pct)
    time.Sleep(5 * time.Minute)                     // đủ lâu để có số liệu
    if errorRate(newGroup) > errorRate(oldGroup)+0.01 {
        rollback()                                  // không chờ ai duyệt
        return
    }
}
```

👉 Chỉ **559 request**, 0,02%, trên 2 server. Phút thứ 5 máy tự lùi: nhóm mới lỗi **28,5%**, nhóm cũ 0,5%.

So với **nhóm cũ cùng thời điểm**, đừng so với hôm qua. Nếu cả hai nhóm cùng lỗi thì vấn đề nằm chỗ khác, và lùi cấu hình không giúp gì.

Giá phải trả: cấu hình tốt cũng mất 20 phút mới tới mọi nơi.

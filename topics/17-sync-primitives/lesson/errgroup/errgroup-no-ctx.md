```go
var g errgroup.Group
for _, s := range services {
    g.Go(func() error { return s.Call(ctx) })
}
return g.Wait()                   // trả lỗi đầu tiên
```

👉 Lỗi đã được trả ra ngoài. Nhưng client vẫn chờ **300 ms**, và 4 dịch vụ làm xong việc cho không ai cả.

`g.Wait()` luôn chờ **tất cả** goroutine kết thúc, kể cả khi đã có lỗi. Đó là chủ ý: không bỏ rơi goroutine nào (chủ đề 15). Muốn chúng kết thúc sớm thì phải **báo** cho chúng biết.

```go
var wg sync.WaitGroup
for _, s := range services {
    wg.Go(func() {
        if err := s.Call(ctx); err != nil {
            log.Println(err)      // rồi sao nữa?
        }
    })
}
wg.Wait()
return nil                        // luôn "thành công"
```

👉 Bấm **Chạy**. Client chờ **300 ms** rồi nhận kết quả thành công, trong khi thanh toán đã lỗi. Trang hiện ra thiếu dữ liệu mà không ai biết.

`WaitGroup` chỉ biết đếm "còn mấy goroutine". Nó **không có chỗ nào để chứa lỗi**, nên bạn phải tự khai báo biến, tự khóa mutex, và rất dễ quên.

**Vẫn dùng khi:** các việc không thể lỗi, hoặc lỗi thật sự không quan trọng.

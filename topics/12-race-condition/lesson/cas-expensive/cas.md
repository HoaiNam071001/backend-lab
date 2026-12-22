```go
for {
    old := v.Load()
    next := expensive(old)               // 20 µs CPU
    if v.CompareAndSwap(old, next) {
        break
    }
    // bị chen: next vô dụng, tính lại
}
```

**Vì sao tốn:** càng nhiều goroutine tranh nhau, mỗi vòng càng chỉ có một người thắng. Những người còn lại đã tính xong mà phải vứt đi.

👉 Bấm **Chạy** và xem **Lần tính thừa** và **CPU đã đốt**. Lần đo trên M1 Pro (8 goroutine): khoảng 8.200 lần tính cho 1.600 lần cập nhật, tức CPU đốt gấp khoảng 5 lần cần thiết.

Thời gian chạy có thể **không** chậm hơn mutex, vì các nhân CPU khác vẫn rảnh để đốt. Trên máy chủ thật, CPU đó lẽ ra phục vụ request khác.

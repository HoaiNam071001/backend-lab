### Chọn đúng loại profile

| Triệu chứng | Xem |
|---|---|
| CPU cao | `profile` (CPU) |
| CPU thấp mà vẫn chậm | `mutex`, `block` |
| RAM tăng dần | `heap` |
| Số goroutine tăng dần | `goroutine` (chủ đề 15) |

Mutex và block profile **tắt sẵn**. Bật bằng:

```go
runtime.SetMutexProfileFraction(5)   // ghi 1 trên 5 lần tranh khóa
runtime.SetBlockProfileRate(10_000)  // khoảng một mẫu cho mỗi 10 µs bị chặn
```

### Đọc mutex profile

Nó chỉ vào người **đang giữ** khóa lúc thả ra, tức là thủ phạm, chứ không phải nạn nhân.

### Sự cố thật

[Roblox 2021](https://about.roblox.com/newsroom/2022/01/roblox-return-to-service-10-28-10-31-2021): 73 giờ ngừng hoạt động, một phần vì tính năng streaming mới của Consul làm nhiều goroutine tranh nhau ít channel hơn. Họ tìm ra nhờ profile và flame graph.

### Câu hỏi phỏng vấn hay gặp

- CPU 5% mà API trả lời mất 3 giây, có thể vì những gì?
- Vì sao không nên gọi mạng khi đang giữ mutex?
- `RWMutex` có cứu được bài này không? (Không. Người nạp vẫn phải giữ khóa ghi.)

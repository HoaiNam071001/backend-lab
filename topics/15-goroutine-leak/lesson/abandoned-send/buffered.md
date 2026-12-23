```go
ch := make(chan string, 1)            // có một chỗ để sẵn
go func() { ch <- slowService() }()   // luôn gửi được, rồi thoát
```

**Ý tưởng:** thêm một ô để đồ. Goroutine đặt kết quả vào ô rồi về, dù có ai đến lấy hay không. Channel và kết quả không ai dùng thì bộ dọn rác thu hồi.

| Ưu | Nhược |
|---|---|
| Chỉ thêm `, 1` | Dịch vụ vẫn chạy hết 50 ms, tốn công cho kết quả không ai cần |
| Dùng được cả khi hàm kia không nhận `ctx` | Bộ đệm phải đủ cho **mọi** lần gửi |

**Lưu ý:** ba goroutine cùng gửi vào `ch` mà chỉ lấy kết quả đầu tiên thì bộ đệm phải ít nhất là 3.

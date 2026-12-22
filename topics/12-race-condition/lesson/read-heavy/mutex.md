```go
mu.Lock()
v := cfg[key]    // đọc cũng phải độc chiếm
mu.Unlock()
```

**Vấn đề:** 8 goroutine cùng muốn đọc thì 7 người phải chờ, dù chẳng ai sửa gì.

👉 Bấm **Chạy** để lấy số mốc, rồi so với hai cách sau.

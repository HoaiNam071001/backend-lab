```go
c.mu.Lock()
v, ok := c.data[key]
c.mu.Unlock()
if ok {
    return v
}
v = loadFromDB(key)          // không giữ khóa
c.mu.Lock()
c.data[key] = v
c.mu.Unlock()
```

👉 **2.500 request/giây**, gấp 13 lần, thời gian chờ khóa gần bằng 0. Giờ tăng worker lên 64 thì được gần 12.000.

Đổi lại, hai request cùng thiếu **một** key sẽ cùng hỏi DB. Muốn tránh thì thêm singleflight (chủ đề 17).

```go
func (c *cache) Get(key int) int {
    c.mu.Lock()
    defer c.mu.Unlock()               // trông rất gọn gàng
    if v, ok := c.data[key]; ok {
        return v
    }
    v := loadFromDB(key)              // 5 ms, vẫn đang giữ khóa
    c.data[key] = v
    return v
}
```

👉 **187 request/giây**, đúng bằng một hàng. Đọc nhật ký:

- CPU profile: chỉ dùng 0,04 nhân. Không có manh mối nào.
- Mutex profile: 100% thời gian chờ là tại `getWide`, tổng cộng **15,6 giây chờ** trong 1 giây chạy (16 worker cùng chờ).

`defer Unlock()` ngay sau `Lock()` là thói quen tốt, nhưng nó giữ khóa tới **hết hàm**. Hàm có gọi mạng hay DB thì đó là vấn đề.

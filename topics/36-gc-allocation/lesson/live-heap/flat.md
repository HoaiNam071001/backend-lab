```go
type User struct {
    Name    [16]byte    // tên nằm ngay trong struct
    Balance int64
}
cache := make([]User, n)    // một khối liền
```

👉 GC gần như không có gì để đếm: chỉ **một** khối lớn. Một lần GC còn khoảng **0,6 ms**, và RAM giảm một nửa.

Go biết kiểu dữ liệu nào **không chứa con trỏ** và bỏ qua bên trong, dù khối đó to bao nhiêu. Cả slice con trỏ cũng dùng được mẹo này: `map[int64]int32` cộng một slice phẳng thay cho `map[string]*User`.

Đổi lại: tên bị giới hạn 16 byte, và code khó đọc hơn. Chỉ đáng khi có **hàng triệu** mục.

```go
type User struct {
    Name    string      // bên trong string là một con trỏ
    Balance int64
}
cache := make([]*User, n)
```

👉 **2 triệu object**: mỗi user một cái, mỗi tên một cái. Một lần GC khoảng **12 ms**. Tăng **Số mục** lên 3 triệu thì khoảng 25 ms.

12 ms này phần lớn chạy **song song** với chương trình, không phải dừng cả 12 ms. Nhưng trong lúc đó GC dùng khoảng 1/4 số CPU, và goroutine nào cấp phát nhiều còn bị bắt làm phụ. Ở production nó hiện ra thành **p99 nhảy lên từng đợt đều đặn**.

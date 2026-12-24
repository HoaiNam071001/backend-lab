```go
var x, y atomic.Int32

x.Store(1)
r1 := y.Load()
```

👉 **0 lượt** sai, thời gian gần như không đổi (39 ms so với 37 ms).

Trong Go, mọi thao tác của `sync/atomic` được đảm bảo diễn ra theo **một thứ tự chung** mà mọi goroutine cùng thấy. Vì vậy lập luận ở bước Vấn đề trở lại đúng.

Atomic làm **hai** việc, mọi người hay chỉ nhớ việc đầu:

1. Đọc, ghi trọn vẹn, không bị xé đôi.
2. **Đảm bảo thứ tự**: ai thấy được giá trị do `Store` ghi thì cũng thấy mọi thứ đã ghi **trước** `Store` đó.

Nhờ việc thứ hai, mẫu sau là đúng:

```go
config = load()          // ghi dữ liệu thường
ready.Store(true)        // rồi mới bật cờ atomic

if ready.Load() { use(config) }     // thấy cờ là chắc chắn thấy config
```

Đổi `ready` thành `bool` thường thì mẫu này sai.

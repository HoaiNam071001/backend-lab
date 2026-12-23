```go
ch := make(chan string)               // không có bộ đệm
go func() { ch <- slowService() }()   // không ai nhận thì kẹt ở đây
```

👉 Bấm **Chạy** rồi mở nhật ký. Lần đo mẫu: 1.000 request, **1.000 goroutine kẹt**, giữ khoảng 12 MB chỉ riêng stack.

Nhật ký in ra đúng thứ bạn sẽ thấy khi dùng **pprof** ở production:

```
goroutine profile: total 1004
1000 @ 0x7ff753ee64ee ...
#  ...goroutine-leak.handle.func1+0x237   experiment.go:...
```

Đọc là: có 1.000 goroutine đang đứng ở **cùng một dòng code**. Một nhóm rất đông, và cứ tăng theo thời gian, chính là chỗ rò.

Để lấy profile này từ service thật:

```go
import _ "net/http/pprof"
go http.ListenAndServe("localhost:6060", nil)   // chỉ mở nội bộ, đừng đưa ra internet
```

```bash
curl "localhost:6060/debug/pprof/goroutine?debug=1" | head -20
```

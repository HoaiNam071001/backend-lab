```go
buf := bytes.NewBuffer(make([]byte, 0, 64*1024))   // xin mới mỗi lần
render(buf, user)
```

👉 Bấm **Chạy**. Lần đo mẫu, 20.000 request: mỗi request xin 64 KB, GC chạy **485 lần**, hết 299 ms.

**Đây vẫn là cách nên viết đầu tiên.** Nó đơn giản và không thể lẫn dữ liệu. Chỉ đổi khi profile (chủ đề 35) cho thấy chỗ này thật sự tốn.

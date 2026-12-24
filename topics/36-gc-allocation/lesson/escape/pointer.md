```go
func newMoney(units int64) *Money {
    return &Money{Units: units}
}
```

👉 Bấm **Chạy**: 1 triệu lần gọi là **1 triệu object** trên heap, 30,5 MB, GC chạy 12 lần. Mỗi lần gọi khoảng **30 ns**.

Muốn biết compiler nghĩ gì:

```bash
go build -gcflags=-m ./topics/36-gc-allocation/
# &money{...} escapes to heap
```

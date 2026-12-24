```go
func newMoney(units int64) Money {
    return Money{Units: units}      // copy 32 byte về stack của người gọi
}
```

👉 **0 object**, khoảng **1 ns** mỗi lần, nhanh hơn gần 30 lần.

Copy vài chục byte trên stack rẻ hơn rất nhiều so với một lần xin heap. Con trỏ chỉ bắt đầu có lợi khi struct to (cỡ vài trăm byte trở lên), và cũng nên đo thử.

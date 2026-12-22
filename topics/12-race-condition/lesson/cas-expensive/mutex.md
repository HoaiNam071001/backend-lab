```go
mu.Lock()
v = expensive(v)   // chỉ một người tính, mỗi lần tính đều có ích
mu.Unlock()
```

**Ý tưởng:** khi làm lại tốn kém, **chờ** rẻ hơn **làm lại**. Goroutine chờ khóa được cho ngủ, không đốt CPU.

Lần đo trên M1 Pro: 1.600 lần tính cho 1.600 lần cập nhật, không thừa lần nào. Tổng thời gian gần bằng CAS, nhưng CPU dùng ít hơn khoảng 5 lần.

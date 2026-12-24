```go
mu.Lock(); x = 1; mu.Unlock()
mu.Lock(); r1 = y; mu.Unlock()
```

👉 **0 lượt** sai, mất 92 ms, chậm hơn atomic hơn 2 lần trong bài này.

Mutex không chỉ để "mỗi lúc một người". `Unlock` của người trước luôn **xảy ra trước** `Lock` của người sau, nên người sau thấy hết những gì người trước đã ghi.

Vì vậy khi **đọc** cũng phải khóa. Chỉ khóa lúc ghi là lỗi rất phổ biến:

```go
func (c *Counter) Value() int { return c.n }   // sai: đọc không khóa
```

**Dùng khi:** có nhiều biến phải đi cùng nhau. Dễ hiểu hơn atomic, nên hãy bắt đầu từ mutex.

```go
producer.Send("orders", orderID, event)  // key = mã đơn
for msg := range partition { handle(msg) } // lần lượt
```

👉 **0 đơn** sai. Vẫn chạy song song 6 làn, vì các đơn khác nhau nằm ở partition khác nhau.

Muốn nhanh hơn trong một partition mà vẫn đúng: chia tiếp cho vài goroutine **theo key**, mỗi goroutine lo một nhóm đơn.

```go
producer.Send("orders", nil, event)     // không có key
```

Không có key thì Kafka rải message ra các partition cho đều.

👉 **233 trên 1.000** đơn kết thúc sai trạng thái.

```go
shard := hash(order.ID) % 8
```

👉 Ghi đều tuyệt đối: shard nóng nhất chỉ 12,6%. Nhưng mỗi lần shop xem đơn phải hỏi **cả 8 shard**.

Hỏi nhiều shard không chỉ tốn gấp 8. Nó **chậm bằng shard chậm nhất**. Mỗi shard có 1% khả năng trả lời chậm thì hỏi 8 shard, khả năng gặp ít nhất một cái chậm là 1 − 0,99⁸ ≈ **8%**. Với 100 shard là 63%.

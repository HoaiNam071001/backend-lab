Chọn bản sao theo **mã người dùng** thay vì luân phiên:

```go
replica := replicas[hash(userID) % len(replicas)]
```

👉 **0 người** thấy rồi mất.

Cái giá: **500 người** gắn với bản sao chậm thì sau 5 lần tải vẫn **chưa thấy** gì. Họ thấy trễ, nhưng không thấy vô lý.

Bản sao đó chết thì họ phải chuyển sang cái khác, và có thể thấy thời gian nhảy một lần.

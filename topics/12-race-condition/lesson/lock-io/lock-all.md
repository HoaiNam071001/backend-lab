```go
mu.Lock()
callService()   // 5 ms: giữ khóa trong lúc chờ mạng
stats[k]++
mu.Unlock()
```

**Vì sao chậm:** khóa chỉ cần bảo vệ `stats[k]++`, chuyện mất vài nano giây. Nhưng nó bị giữ suốt 5 ms chờ mạng. Mọi request khác xếp hàng phía sau.

👉 Bấm **Chạy** và để ý **p50** và **p99**. Request đến sau chờ lâu hơn hẳn request đến trước. Lần đo trên máy M1 Pro: 200 request mất khoảng **1.100 ms**.

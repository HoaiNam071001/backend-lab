Đưa bộ đếm ra Redis cho cả 8 server dùng chung:

```go
n := redis.Get(key)
if n >= 100 { return false }
redis.Set(key, n+1)
```

👉 Lọt cả **1.000** request. **Tệ hơn** cả cách trước!

Có 40 request chạy cùng lúc, tất cả cùng đọc một số rồi cùng ghi đè số giống nhau. Bộ đếm nhích rất chậm trong khi request thì ào qua. Kẻ tấn công lại chính là người gửi dồn dập như vậy.

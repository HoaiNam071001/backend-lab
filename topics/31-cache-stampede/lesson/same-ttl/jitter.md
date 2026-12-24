```go
ttl := 5*time.Minute + rand.N(2*time.Minute) - time.Minute   // 4 đến 6 phút
```

👉 Giây đông nhất còn **102 query**, ít hơn 20 lần. Trung bình gần như không đổi (31).

Lượng việc vẫn vậy, chỉ là **không dồn vào một lúc**. Và qua mỗi vòng, các key lại lệch nhau thêm.

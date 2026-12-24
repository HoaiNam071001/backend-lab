Bật transaction của Kafka:

```go
producer.BeginTransaction()
producer.Send("B", ketQua)
sendEmail(khach)                          // ← nằm trong, nhưng không được bảo vệ
producer.SendOffsetsToTransaction(offsets)
producer.CommitTransaction()
```

👉 Topic B sạch: **0** trùng. Email vẫn trùng **20**.

Trong B thực ra có 1.020 bản ghi. 20 bản thuộc về transaction bị hủy, người đọc đặt `isolation.level=read_committed` thì không thấy. Mặc định là `read_uncommitted`, **vẫn thấy hết**.

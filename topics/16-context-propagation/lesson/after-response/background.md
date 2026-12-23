```go
go audit.Write(context.Background(), event)
```

Đủ 50 log. Nhưng **không log nào có trace ID**.

`context.Background()` là một context **trống trơn**: không bị hủy, nhưng cũng mất hết những gì middleware đã gắn vào như trace ID, user ID, logger. Khi điều tra sự cố, bạn có một dòng log mà không biết của request nào.

Nó còn thiếu timeout: DB treo thì goroutine này kẹt mãi (chủ đề 15).

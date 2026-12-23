```go
go audit.Write(r.Context(), event)
```

👉 Bấm **Chạy**. Lần đo mẫu: 50 response thành công, **0 log** ghi được.

`r.Context()` sống đúng bằng request. Việc nào cần sống lâu hơn request thì không thể dùng nó.

```go
ctx := context.WithoutCancel(r.Context())               // giữ giá trị, bỏ tín hiệu hủy
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)  // đặt hạn riêng
go func() {
    defer cancel()
    audit.Write(ctx, event)
}()
```

**Ý tưởng:** `context.WithoutCancel` (từ Go 1.21) sao chép context nhưng không nối dây hủy. Vừa sống lâu hơn request, vừa giữ được trace ID.

Nó cũng bỏ luôn deadline cũ, nên **bắt buộc** đặt hạn mới.

| Ưu | Nhược |
|---|---|
| Đủ log, đủ trace ID | Tiến trình bị tắt giữa chừng thì vẫn mất |
| Khách không phải chờ | Tải cao thì sinh ra rất nhiều goroutine, nên giới hạn lại (chủ đề 14) |

**Khi không được phép mất:** goroutine nền không đủ an toàn. Hãy ghi log **trong cùng transaction** với dữ liệu, hoặc ghi vào bảng job (chủ đề 09) hay outbox (chủ đề 23).

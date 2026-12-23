Mỗi bản hỏng một kiểu:

- `r.Context()`: mất log.
- `context.Background()`: đủ log nhưng mất trace ID.
- `WithoutCancel` kèm timeout: đủ cả hai.

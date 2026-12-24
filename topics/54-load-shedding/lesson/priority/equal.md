```go
select {
case queue <- r:
default:
    return 503                // đầy thì từ chối, bất kể là ai
}
```

👉 Bấm **Chạy**. Chỉ **52% thanh toán** được nhận, đúng bằng tỉ lệ của thống kê.

Hàng đợi có giới hạn, từ chối sớm, server không sập: mọi thứ của chủ đề 14 đều làm đúng. Chỉ thiếu việc phân biệt cái nào quan trọng.

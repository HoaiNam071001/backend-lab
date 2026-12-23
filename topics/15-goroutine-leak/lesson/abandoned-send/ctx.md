```go
go func() {
    r, err := slowService(ctx)        // dịch vụ tự dừng khi ctx bị hủy
    if err != nil {
        return
    }
    select {
    case ch <- r:
    case <-ctx.Done():                // không ai nhận thì thoát
    }
}()
```

**Ý tưởng:** goroutine nào cũng phải biết **khi nào nên dừng**. Khi handler bỏ đi, `ctx` bị hủy, và cả lời gọi dịch vụ lẫn việc gửi kết quả đều có đường thoát.

| Ưu | Nhược |
|---|---|
| Dừng ngay, không làm việc thừa | Dịch vụ bên dưới phải nhận và tôn trọng `ctx` |
| Trả lại connection sớm | Dài hơn |

**Dùng khi:** gần như luôn luôn. Kết hợp với bộ đệm 1 cho gọn: có bộ đệm thì không cần `select` lúc gửi nữa.

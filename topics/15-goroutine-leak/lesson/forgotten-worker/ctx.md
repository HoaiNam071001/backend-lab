```go
ctx, cancel := context.WithCancel(ctx)
defer cancel()                 // hàm kết thúc kiểu gì cũng báo dừng

go func() {
    for {
        select {
        case j := <-jobs:
            results <- handle(j)
        case <-ctx.Done():     // được bảo dừng
            return
        }
    }
}()
```

**Ý tưởng:** `defer cancel()` chạy dù hàm kết thúc bình thường, lỗi hay panic. Worker luôn có đường thoát.

| Ưu | Nhược |
|---|---|
| Dừng được bất cứ lúc nào | Việc còn trong channel có thể bị bỏ lại |
| Không cần biết ai là bên gửi cuối cùng | Dài hơn |

Khi cả hai nhánh `select` cùng sẵn sàng, Go chọn **ngẫu nhiên**. Vì vậy đừng hủy trước khi nhận đủ kết quả, nếu bạn cần làm hết mọi việc.

**Dùng khi:** worker chạy nền suốt đời chương trình, dừng khi tắt service.

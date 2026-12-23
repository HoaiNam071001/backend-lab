```go
func share(ctx context.Context, callsLeft int) (context.Context, context.CancelFunc) {
    end, _ := ctx.Deadline()
    return context.WithTimeout(ctx, time.Until(end)/time.Duration(callsLeft))
}

c, cancel := share(ctx, 3)      // còn 300 ms, 3 lời gọi: được 100 ms
user := callUser(c)             // chỉ dùng 40 ms
cancel()
c, cancel = share(ctx, 2)       // còn 260 ms, 2 lời gọi: được 130 ms
```

**Ý tưởng:** coi thời gian như tiền. Có 300 ms cho cả chuyến, chia phần cho từng chặng. Chặng nào tiêu ít thì phần dư dồn cho chặng sau.

Lần đo mẫu: trả lời sau **210 ms**, có **2/3** dữ liệu thật. Giá bị cắt ở 130 ms, tồn kho vẫn chạy bình thường. Trang hiện ra đủ, chỉ thiếu giá.

| Ưu | Nhược |
|---|---|
| Lỗi một chỗ không lan sang chỗ khác | Phức tạp hơn |
| | Chia đều chưa chắc hợp lý, dịch vụ quan trọng nên được nhiều hơn |

Phải kèm **phương án dự phòng**: giá lấy từ cache, hoặc hiện "đang cập nhật".

**Còn cách nữa:** ba lời gọi không phụ thuộc nhau thì gọi **song song** bằng `errgroup`. Khi đó mỗi lời gọi đều có gần đủ 300 ms.

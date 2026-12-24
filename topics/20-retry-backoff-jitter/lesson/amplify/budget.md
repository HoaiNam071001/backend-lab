```go
func (b *budget) onRequest() { b.tokens = min(b.tokens+0.1, 10) }   // mỗi request góp 0,1
func (b *budget) allow() bool {                                     // mỗi lần retry tốn 1
    if b.tokens < 1 { return false }
    b.tokens--
    return true
}
```

**Ý tưởng:** retry là tiền tiêu vặt. Cứ 10 request bình thường thì được tiêu 1 lần retry. Lỗi lẻ tẻ thì luôn đủ tiền. Hỏng hàng loạt thì hết tiền rất nhanh và **tự ngừng retry**.

👉 DB hỏng hẳn: chỉ **1,1 lời gọi** mỗi lần bấm. Retry không bao giờ làm tải tăng quá khoảng 10%.

Giờ đổi **DB lỗi (%)** thành 5: người dùng thấy **0 lỗi** trên 1.000 lần bấm, y như bản không giới hạn. Budget chỉ siết khi thật sự cần siết.

| Ưu | Nhược |
|---|---|
| Tự thích nghi: lỗi ít thì giúp, lỗi nhiều thì thôi | Phải giữ trạng thái trong mỗi client |
| Có trần rõ ràng cho tải thêm | Một phần lỗi tạm thời không được thử lại khi hệ thống đang tệ |

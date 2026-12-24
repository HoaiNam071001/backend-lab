### Chọn cách nào

| Tình huống | Dùng |
|---|---|
| Cần **tất cả**, một cái lỗi là hỏng | `errgroup.WithContext` |
| Có gì hiện nấy, thiếu cũng được | Mỗi việc tự xử lý lỗi, trả `nil` cho errgroup |
| Muốn thấy **mọi** lỗi, không chỉ lỗi đầu | Tự gom rồi `errors.Join` |
| Rất nhiều việc | Thêm `g.SetLimit(n)` (chủ đề 14) |

### Cần nhớ

- Hủy chỉ có tác dụng nếu hàm được gọi **nghe** `ctx` (chủ đề 16).
- Mỗi goroutine ghi vào **ô riêng** của mình (`results[i] = r`) thì không cần mutex. `g.Wait()` đảm bảo bạn đọc được đầy đủ sau đó (chủ đề 18).
- Panic trong goroutine: từ các bản mới, `errgroup` có thể đưa panic sang chỗ gọi `Wait`. Đọc tài liệu đúng phiên bản bạn dùng trước khi dựa vào điều này.

### Câu hỏi phỏng vấn hay gặp

- `errgroup` hơn `WaitGroup` ở đâu?
- Gọi 5 dịch vụ song song, một cái lỗi thì hủy phần còn lại, viết thế nào?

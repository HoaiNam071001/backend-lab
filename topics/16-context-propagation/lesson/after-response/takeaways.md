### Chọn context nào

| Việc | Context |
|---|---|
| Phục vụ chính request này | `r.Context()` |
| Phải xong dù client bỏ đi (ghi log, dọn dẹp, hoàn tác) | `WithoutCancel(r.Context())` + `WithTimeout` |
| Chạy suốt đời chương trình | Context gốc tạo trong `main`, hủy khi tắt |

- Dọn dẹp trong `defer` cũng dính lỗi này: `tx.Rollback(ctx)` với `ctx` đã hủy có thể không gửi được lệnh. Hãy dùng context riêng có timeout ngắn.
- Khi tắt service, phải chờ các goroutine nền xong (`WaitGroup`), nếu không vẫn mất việc.

**Câu hỏi phỏng vấn:** *"Truyền r.Context() vào goroutine nền thì có vấn đề gì? Dùng context.Background() thay thế có ổn không?"*

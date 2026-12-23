### Những chỗ hay rò khác

| Chỗ rò | Cách sửa |
|---|---|
| Quên `resp.Body.Close()` sau khi gọi HTTP | `defer resp.Body.Close()` ngay sau khi kiểm tra lỗi |
| Quên gọi `cancel` của `context.WithTimeout` | `defer cancel()`, `go vet` có cảnh báo |
| Vòng lặp vô hạn với `time.Ticker` | Thêm nhánh `ctx.Done()` |
| Gửi hoặc nhận trên channel `nil` | Luôn khởi tạo bằng `make` |
| Kết nối websocket đã đứt mà vòng đọc không biết | Đặt read deadline và ping |

### Tắt service cho gọn

Khi nhận tín hiệu tắt: ngừng nhận việc mới, đóng channel, chờ worker làm nốt (có giới hạn thời gian), rồi mới thoát.

### Câu hỏi phỏng vấn hay gặp

- Ai nên đóng channel, bên gửi hay bên nhận? Đóng hai lần thì sao?
- Làm sao dừng 10 worker cùng lúc?

### Chọn giới hạn bao nhiêu

| Việc chủ yếu là | Giới hạn nên bắt đầu |
|---|---|
| Tính toán (CPU) | `runtime.GOMAXPROCS(0)`, thêm nữa cũng không nhanh hơn |
| Gọi DB | Nhỏ hơn cỡ connection pool |
| Gọi API ngoài | Theo giới hạn họ công bố |

Rồi đo và chỉnh. Công thức ước lượng (định luật Little):

> số việc chạy cùng lúc = số việc mỗi giây × thời gian mỗi việc

Muốn 1.000 việc/giây, mỗi việc 20 ms thì cần khoảng 20 việc cùng lúc.

### Cần nhớ

- Viết `go` trong vòng lặp là phải hỏi: **tối đa bao nhiêu cái?**
- Giới hạn này chỉ trong **một** instance. 10 instance × 50 là 500 lời gọi. Cần giới hạn chung thì xem chủ đề 22.

### Câu hỏi phỏng vấn hay gặp

- Goroutine rẻ như vậy, sao còn cần worker pool?
- Tải 10.000 URL, tối đa 20 cái cùng lúc, gặp lỗi thì dừng. Viết thế nào?

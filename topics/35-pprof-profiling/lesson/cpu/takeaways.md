### Tự lấy profile

Từ test hoặc benchmark:

```bash
go test -bench . -cpuprofile cpu.out ./...
go tool pprof -top cpu.out
```

Từ server đang chạy, thêm `import _ "net/http/pprof"` và mở cổng riêng cho nội bộ:

```bash
go tool pprof "http://localhost:6060/debug/pprof/profile?seconds=10"
```

### Đọc hai cột

- **flat**: thời gian trong **chính** hàm đó.
- **cum**: tính cả những hàm nó gọi. Bảng trong bài là cum.

Hàm `cum` cao mà `flat` thấp nghĩa là nó gọi ai đó tốn kém. Đi xuống tiếp.

**Flame graph** vẽ cum bằng bề ngang: thanh rộng là tốn nhiều, chồng lên trên là bị gọi. Tìm thanh **rộng nhất mà bạn sửa được**.

### Cẩn thận

- Đừng mở `/debug/pprof` ra internet: lộ thông tin, và ai cũng bắt server chạy profile được.
- Profile lúc rảnh không nói gì về lúc cao điểm. Lấy khi đang có tải thật.

### Câu hỏi phỏng vấn hay gặp

- API chậm, bạn bắt đầu từ đâu?
- `flat` khác `cum` thế nào?
- Hàm chiếm 10% CPU, tối ưu hết cỡ thì nhanh hơn được bao nhiêu?

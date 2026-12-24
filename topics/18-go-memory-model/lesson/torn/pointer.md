```go
var current atomic.Pointer[Config]

next := &Config{Host: "10.0.0.2", Port: 6000}   // dựng xong bản mới, chưa ai thấy
current.Store(next)                             // đổi con trỏ: một bước duy nhất

c := current.Load()                             // người đọc: luôn là một bản trọn vẹn
```

**Ý tưởng:** không sửa bản đang dùng. Làm bản mới ở chỗ riêng, xong rồi **đổi bảng chỉ đường** sang bản mới. Ai đang cầm bản cũ cứ dùng tiếp, GC dọn khi không còn ai cầm.

👉 Lần đo mẫu: **0 lần** đọc rách và **43 triệu lần đọc**, nhanh hơn `RWMutex` khoảng 20 lần.

| Ưu | Nhược |
|---|---|
| Đọc gần nhanh như không khóa | Mỗi lần ghi phải tạo cả bản mới |
| Người đọc không bao giờ phải chờ | Hai người cùng ghi thì cần thêm `CompareAndSwap` hoặc mutex ở phía ghi |

**Quy tắc sống còn:** đã `Store` rồi thì **không sửa** bản đó nữa. `current.Load().Port = 7000` là quay lại đúng lỗi ban đầu.

**Dùng khi:** đọc rất nhiều, ghi hiếm. Cấu hình, bảng định tuyến, feature flag.

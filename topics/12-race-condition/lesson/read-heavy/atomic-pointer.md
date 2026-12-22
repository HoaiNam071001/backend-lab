```go
var snap atomic.Pointer[map[string]int]

// đọc: không khóa gì cả
m := *snap.Load()
v := m[key]

// ghi: chép cả bảng, sửa bản chép, rồi đổi con trỏ
old := *snap.Load()
next := make(map[string]int, len(old))
for k, x := range old { next[k] = x }
next[key] = v
snap.Store(&next)   // nhiều người ghi thì cần CAS hoặc một mutex riêng cho phía ghi
```

**Ý tưởng: copy-on-write.** Bảng đã công bố thì không bao giờ bị sửa nữa, nên người đọc không cần khóa. Muốn đổi thì tạo bảng mới rồi đổi con trỏ.

Lần đo trên M1 Pro với tham số mặc định: nhanh hơn Mutex và RWMutex khoảng **40–50 lần**.

| Ưu | Nhược |
|---|---|
| Đọc nhanh nhất, không tranh chấp gì | Mỗi lần ghi chép **cả bảng**: bảng 1 triệu phần tử ghi mỗi giây thì rất tốn |
| Người đọc đang dùng bản cũ không bị ảnh hưởng khi có bản mới | Người đọc có thể thấy bản cũ thêm một chút sau khi đã ghi |

**Dùng khi:** dữ liệu nhỏ đến vừa, ghi rất hiếm. Đây là cách nhiều thư viện nạp lại cấu hình (hot reload) không cần khởi động lại.

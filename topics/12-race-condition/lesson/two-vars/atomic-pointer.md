```go
type accounts struct{ a, b int64 }   // một bản chụp, không bao giờ sửa sau khi tạo

var snap atomic.Pointer[accounts]

// chuyển tiền: tạo bản chụp MỚI rồi đổi con trỏ
for {
    old := snap.Load()
    next := &accounts{old.a - x, old.b + x}
    if snap.CompareAndSwap(old, next) {
        break
    }
}

// kiểm toán: lấy con trỏ, đọc thoải mái, không khóa
s := snap.Load()
sum := s.a + s.b
```

**Ý tưởng:** gom hai biến vào một struct và **thay cả struct** bằng một lần đổi con trỏ. Người đọc hoặc thấy bản cũ, hoặc thấy bản mới, không bao giờ thấy bản nửa vời.

```timeline
{
  "title": "Đổi cả bản chụp bằng một lần đổi con trỏ",
  "lanes": ["Người chuyển tiền", "Kiểm toán"],
  "mem": {"snap": "{A:500, B:500}"},
  "steps": [
    {"lane": 0, "kind": "info", "text": "tạo {A:400, B:600}", "note": "Bản mới được tạo riêng, chưa ai nhìn thấy."},
    {"lane": 1, "kind": "read", "text": "đọc snap → {500, 500}", "note": "Kiểm toán vẫn thấy bản cũ, tổng 1.000: đúng."},
    {"lane": 0, "kind": "ok", "text": "CAS con trỏ ✓", "set": {"snap": "{A:400, B:600}"}, "note": "Một phép đổi con trỏ nguyên tử."},
    {"lane": 1, "kind": "read", "text": "đọc snap → {400, 600}", "note": "Lần đọc sau thấy bản mới, tổng vẫn 1.000."}
  ],
  "end": {"ok": true, "text": "Người đọc không bao giờ bị chặn và không bao giờ thấy trạng thái sai"}
}
```

| Ưu | Nhược |
|---|---|
| Người đọc không khóa, không chờ, đọc rất nhiều lần | Mỗi lần ghi phải cấp phát một struct mới, nên ghi chậm hơn |
| Không thể quên khóa ở chỗ đọc | Struct lớn hoặc ghi dày thì tốn bộ nhớ và GC |

**Dùng khi:** đọc nhiều hơn ghi rất nhiều, dữ liệu nhỏ. Ví dụ cấu hình, bảng định tuyến, danh sách feature flag.

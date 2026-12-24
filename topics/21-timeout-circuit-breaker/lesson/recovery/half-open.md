```go
if state == open && time.Since(openedAt) > 200*time.Millisecond {
    state = halfOpen
}
if state == halfOpen {
    if probing { return errOpen }     // mỗi lúc chỉ MỘT request đi thăm dò
    probing = true
}
// thăm dò lỗi      → mở lại ngay
// 10 lần liền tốt  → đóng
```

**Half-open** (nửa mở): cho từng người một vào xem thử, những người khác tiếp tục bị từ chối ngay.

```timeline
{
  "title": "Vào từng người một",
  "lanes": ["Breaker", "Dịch vụ"],
  "mem": {"breaker": "mở", "đã phục vụ": 0},
  "steps": [
    {"lane": 0, "kind": "info", "text": "hết giờ: nửa mở", "set": {"breaker": "nửa mở"}},
    {"lane": 0, "kind": "send", "text": "cho 1 request vào"},
    {"lane": 1, "kind": "ok", "text": "tốt", "set": {"đã phục vụ": 1}},
    {"lane": 0, "kind": "send", "text": "cho request tiếp theo …"},
    {"lane": 1, "kind": "ok", "text": "10 lần liền đều tốt", "set": {"đã phục vụ": 10}, "note": "Vừa thăm dò, vừa giúp dịch vụ ấm dần lên."},
    {"lane": 0, "kind": "ok", "text": "đóng, cho tất cả vào", "set": {"breaker": "đóng"}}
  ],
  "end": {"ok": true, "text": "Hồi phục sau khoảng 0,33 giây kể từ lúc dậy"}
}
```

👉 Dịch vụ **không sập lại lần nào**, và 100% request cuối cùng thành công.

**Đánh đổi:** trong lúc thăm dò, phần lớn người dùng vẫn nhận dữ liệu dự phòng dù dịch vụ đã dậy. Cần thăm dò càng nhiều thì càng chắc, nhưng hồi phục càng chậm.

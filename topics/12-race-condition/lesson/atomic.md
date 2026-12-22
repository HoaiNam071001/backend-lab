```go
var c atomic.Int64

// trong mỗi goroutine:
c.Add(1)   // đọc + cộng + ghi trong MỘT lệnh CPU, không ai chen vào được
```

```timeline
{
  "title": "atomic.Add: đọc, cộng, ghi là một bước không chia cắt",
  "lanes": ["Goroutine A", "Goroutine B"],
  "mem": {"c": 5},
  "steps": [
    {"lane": 0, "kind": "write", "text": "c.Add(1)", "set": {"c": 6}, "note": "CPU khóa đúng ô nhớ chứa c trong vài nano giây, đọc, cộng, ghi rồi nhả."},
    {"lane": 1, "kind": "write", "text": "c.Add(1)", "set": {"c": 7}, "note": "B không thể chen vào giữa bước của A, nên luôn thấy giá trị mới nhất."}
  ],
  "end": {"ok": true, "text": "c = 7: đúng, không ai phải ngủ chờ."}
}
```

**Ý tưởng:** CPU có sẵn lệnh nguyên tử (`LOCK XADD` trên Intel, `LDADD` trên Apple M). Ba bước đọc, cộng, ghi gộp thành một, nên không còn khe hở để chen.

Ở đây không có khoảng giữa đọc và ghi, nên tham số "Mở rộng cửa sổ race" không ảnh hưởng gì.

| Ưu | Nhược |
|---|---|
| Nhanh nhất, không có goroutine nào phải ngủ chờ | Chỉ bảo vệ **một** giá trị |
| Code ngắn | Hai lệnh atomic liền nhau **không** còn nguyên tử. Ví dụ `if c.Load() > 0 { c.Add(-1) }` vẫn có race |

**Dùng khi:** bộ đếm, cờ bật/tắt, số thứ tự tăng dần.

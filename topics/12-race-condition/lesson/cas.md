```go
var c atomic.Int64

// trong mỗi goroutine:
for {
    old := c.Load()
    if c.CompareAndSwap(old, old+1) {  // chỉ ghi NẾU c vẫn bằng old
        break                          // thành công
    }
    // có goroutine khác đổi c trước mình: đọc lại và thử lại
}
```

```timeline
{
  "title": "CAS: bị chen thì làm lại",
  "lanes": ["Goroutine A", "Goroutine B"],
  "mem": {"c": 5},
  "steps": [
    {"lane": 0, "kind": "read", "text": "old = 5"},
    {"lane": 1, "kind": "read", "text": "old = 5", "note": "Cả hai cùng đọc 5, giống hệt bản lỗi."},
    {"lane": 0, "kind": "ok", "text": "CAS(5 → 6) ✓", "set": {"c": 6}, "note": "c vẫn là 5 nên A ghi được."},
    {"lane": 1, "kind": "fail", "text": "CAS(5 → 6) ✗", "note": "c đã thành 6, không còn là 5 như B tưởng. CAS từ chối ghi. Đây là chỗ khác với bản lỗi."},
    {"lane": 1, "kind": "retry", "text": "thử lại: old = 6"},
    {"lane": 1, "kind": "ok", "text": "CAS(6 → 7) ✓", "set": {"c": 7}}
  ],
  "end": {"ok": true, "text": "c = 7: đúng, nhưng B làm hai lần. Càng đông người tranh thì càng làm lại nhiều."}
}
```

**Ý tưởng: lạc quan.** Không khóa ai cả. Cứ làm, đến lúc ghi thì kiểm tra xem giá trị có bị ai đổi chưa. Bị đổi thì làm lại từ đầu.

Xem số **"Lần CAS phải thử lại"** sau khi chạy. Càng nhiều goroutine tranh nhau thì càng phải thử lại nhiều, và càng tốn CPU vô ích.

| Ưu | Nhược |
|---|---|
| Không giữ khóa, không goroutine nào bị treo chờ | Tranh chấp cao thì thử lại liên tục, chậm hơn cả mutex |
| Làm được phép biến đổi tùy ý, không chỉ cộng | Code dài hơn, dễ viết sai vòng lặp |

**Liên hệ:** đây chính là ý tưởng của **optimistic locking** trong database (`UPDATE ... WHERE version = $old`), xem chủ đề 13.

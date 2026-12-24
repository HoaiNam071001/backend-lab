```go
slot := rand.IntN(16)
tx.Exec(ctx, "UPDATE counters SET n = n + 1 WHERE post_id = 1 AND slot = $1", slot)

// đọc: cộng các ngăn lại
SELECT sum(n) FROM counters WHERE post_id = 1
```

**Ý tưởng:** một dòng thành 16 dòng. Mỗi người chọn ngẫu nhiên một ngăn, nên ít khi đụng nhau. Như chia một thùng quyên góp thành 16 thùng, cuối ngày đếm rồi cộng lại.

```timeline
{
  "title": "Mỗi người một ngăn",
  "lanes": ["An", "Bình", "Chi"],
  "mem": {"ngăn 3": 0, "ngăn 7": 0, "ngăn 12": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "ngăn 7 + 1", "set": {"ngăn 7": 1}},
    {"lane": 1, "kind": "write", "text": "ngăn 3 + 1", "set": {"ngăn 3": 1}, "note": "Khác dòng nên không phải chờ An."},
    {"lane": 2, "kind": "write", "text": "ngăn 12 + 1", "set": {"ngăn 12": 1}},
    {"lane": 0, "kind": "read", "text": "SELECT sum(n) → 3"}
  ],
  "end": {"ok": true, "text": "Ba người cùng ghi một lúc"}
}
```

👉 Lần đo mẫu: **203 ms**, nhanh hơn 9 lần. Thử đổi số ngăn: 4 ngăn mất 479 ms, 64 ngăn mất 116 ms.

| Ưu | Nhược |
|---|---|
| Vẫn chính xác, vẫn trong transaction | Đọc phải cộng nhiều dòng |
| Tăng số ngăn là nhanh thêm | Khó kiểm tra điều kiện trên tổng, ví dụ "còn hàng không" |

**Dùng khi:** cần chính xác ngay, ghi nhiều hơn đọc.

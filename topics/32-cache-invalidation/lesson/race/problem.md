Giá sản phẩm nằm ở **hai nơi**: database và cache. Sửa giá là phải động tới cả hai, mà không có transaction chung. Bốn cách, cách nào cũng nghe hợp lý.

Ví dụ với "ghi database rồi ghi luôn cache":

```timeline
{
  "title": "Người sửa trước lại ghi cache sau",
  "lanes": ["Người sửa 1", "Database", "Cache", "Người sửa 2"],
  "mem": {"database": 0, "cache": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "database = 1", "set": {"database": 1}},
    {"lane": 3, "kind": "write", "text": "database = 2", "set": {"database": 2}},
    {"lane": 3, "kind": "write", "text": "cache = 2", "set": {"cache": 2}},
    {"lane": 0, "kind": "write", "text": "cache = 1", "set": {"cache": 1}, "note": "Bị khựng lại vài chục mili giây, giờ mới tới."}
  ],
  "end": {"ok": false, "text": "Database 2, cache 1, và không ai sửa nữa"}
}
```

Bài này thử 20.000 lần: 2 người sửa và 3 người xem, gần như cùng lúc, mỗi thao tác mất vài mili giây và thỉnh thoảng khựng lại. Khi **tất cả đã xong**, so cache với database.

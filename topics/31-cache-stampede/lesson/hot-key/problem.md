Trang chủ có một khối "bán chạy nhất", tính mất 0,3 giây nên được cache 1 giây. Có 1.000 người mở trang mỗi giây. Lúc key **hết hạn** thì sao?

```timeline
{
  "title": "Trong 0,3 giây đó",
  "lanes": ["Người dùng", "Cache", "Database"],
  "mem": {"query đang chạy": 0},
  "steps": [
    {"lane": 1, "kind": "info", "text": "key hết hạn"},
    {"lane": 0, "kind": "read", "text": "người thứ 1: cache không có"},
    {"lane": 2, "kind": "write", "text": "bắt đầu tính", "set": {"query đang chạy": 1}},
    {"lane": 0, "kind": "read", "text": "người thứ 2: vẫn không có", "note": "Người thứ 1 chưa tính xong, nên cache vẫn trống."},
    {"lane": 2, "kind": "write", "text": "tính lại từ đầu", "set": {"query đang chạy": 2}},
    {"lane": 0, "kind": "info", "text": "... 298 người nữa"},
    {"lane": 2, "kind": "fail", "text": "300 câu giống hệt nhau", "set": {"query đang chạy": 300}}
  ],
  "end": {"ok": false, "text": "Database gục, và cache không bao giờ được nạp lại"}
}
```

Hiện tượng này gọi là **cache stampede** (giẫm đạp), hay thundering herd. Trớ trêu là cache càng hiệu quả thì cú sốc khi nó hết hạn càng lớn.

Dữ liệu quá lớn cho một máy, nên chia ra 4 máy. Key nào nằm ở đâu? Cách đầu tiên ai cũng nghĩ tới:

> máy = hash(key) % 4

Chạy tốt cả năm. Rồi đầy, bạn thêm máy thứ 5.

```timeline
{
  "title": "4 thành 5",
  "lanes": ["Key", "Lúc có 4 máy", "Lúc có 5 máy"],
  "mem": {"phải dời": 0},
  "steps": [
    {"lane": 0, "kind": "info", "text": "hash = 20"},
    {"lane": 1, "kind": "read", "text": "20 % 4 = máy 0"},
    {"lane": 2, "kind": "ok", "text": "20 % 5 = máy 0, may quá"},
    {"lane": 0, "kind": "info", "text": "hash = 21"},
    {"lane": 1, "kind": "read", "text": "21 % 4 = máy 1"},
    {"lane": 2, "kind": "ok", "text": "21 % 5 = máy 1"},
    {"lane": 0, "kind": "info", "text": "hash = 24"},
    {"lane": 1, "kind": "read", "text": "24 % 4 = máy 0"},
    {"lane": 2, "kind": "fail", "text": "24 % 5 = máy 4", "set": {"phải dời": 1}},
    {"lane": 0, "kind": "info", "text": "hash = 25"},
    {"lane": 1, "kind": "read", "text": "25 % 4 = máy 1"},
    {"lane": 2, "kind": "fail", "text": "25 % 5 = máy 0", "set": {"phải dời": 2}, "note": "Dời từ máy cũ sang máy cũ. Hoàn toàn vô ích."}
  ],
  "end": {"ok": false, "text": "Cứ 20 key thì 16 key phải chuyển nhà"}
}
```

Với cache thì còn tệ hơn: key đổi chỗ nghĩa là **mất cache**. Thêm một máy để đỡ tải, và 80% request rơi thẳng xuống database.

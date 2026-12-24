Dịch vụ chậm, bạn lấy CPU profile như bài trước và thấy... gần như trống. CPU rảnh 99%. Vậy chương trình làm gì cả ngày?

**Nó chờ.** CPU profile chỉ thấy lúc đang chạy, không thấy lúc đang đứng xếp hàng.

```timeline
{
  "title": "Một mutex, một hàng",
  "lanes": ["Request A", "Cache (mutex)", "Request B"],
  "mem": {"khóa": "trống"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "Lock()", "set": {"khóa": "A"}},
    {"lane": 0, "kind": "read", "text": "không có trong cache → hỏi DB 5 ms", "note": "Vẫn đang cầm khóa."},
    {"lane": 2, "kind": "wait", "text": "Lock()... chờ", "note": "B cần một key khác hẳn, không liên quan gì tới A."},
    {"lane": 0, "kind": "unlock", "text": "Unlock()", "set": {"khóa": "B"}},
    {"lane": 2, "kind": "read", "text": "giờ mới được hỏi DB 5 ms"}
  ],
  "end": {"ok": false, "text": "Có 14 nhân CPU mà mỗi lúc chỉ một request được làm việc"}
}
```

Như một quán có 14 đầu bếp nhưng chỉ một chìa khóa kho. Ai vào kho lấy đồ cũng cầm chìa khóa đi chợ luôn.

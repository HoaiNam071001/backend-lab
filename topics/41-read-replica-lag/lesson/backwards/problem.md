Có hai bản sao để chia tải. Một cái đang nghẽn, trễ 5 giây. Mỗi lần tải trang, load balancer chọn một cái:

```timeline
{
  "title": "Bình luận chập chờn",
  "lanes": ["Người xem", "Bản sao nhanh", "Bản sao chậm"],
  "steps": [
    {"lane": 0, "kind": "read", "text": "tải lần 1"},
    {"lane": 1, "kind": "ok", "text": "có bình luận mới"},
    {"lane": 0, "kind": "read", "text": "tải lần 2"},
    {"lane": 2, "kind": "fail", "text": "không có bình luận nào", "note": "Nó chưa nhận được. Với người xem thì thời gian vừa chạy lùi."},
    {"lane": 0, "kind": "read", "text": "tải lần 3"},
    {"lane": 1, "kind": "ok", "text": "lại có"}
  ],
  "end": {"ok": false, "text": "Có, không, rồi lại có"}
}
```

Thấy chậm thì người ta hiểu được. Thấy rồi **mất** thì người ta mất niềm tin.

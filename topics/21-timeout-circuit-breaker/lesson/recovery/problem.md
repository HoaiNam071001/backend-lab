Dịch vụ phụ thuộc bị chết, rồi khởi động lại sau nửa giây. Tưởng là hết chuyện.

Nhưng một dịch vụ **vừa dậy** rất yếu: cache trống nên câu nào cũng phải xuống DB, connection chưa mở. Trong bài, lúc này nó chỉ chịu được **3 request cùng lúc**, còn tải thật cần khoảng 8. Phục vụ xong 10 request thì nó nóng máy và chịu được mọi tải.

```timeline
{
  "title": "Vừa dậy đã bị đè",
  "lanes": ["Client", "Dịch vụ"],
  "mem": {"dịch vụ": "chết"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "400 request mỗi giây, không ngừng"},
    {"lane": 1, "kind": "info", "text": "khởi động xong", "set": {"dịch vụ": "dậy, còn lạnh"}},
    {"lane": 0, "kind": "send", "text": "ập vào ngay"},
    {"lane": 1, "kind": "fail", "text": "request thứ 4 → sập", "set": {"dịch vụ": "chết"}, "note": "Cần phục vụ 10 request để nóng máy, mà chưa kịp thì đã gục."},
    {"lane": 1, "kind": "info", "text": "khởi động lại …", "set": {"dịch vụ": "dậy, còn lạnh"}},
    {"lane": 0, "kind": "send", "text": "lại ập vào"},
    {"lane": 1, "kind": "fail", "text": "lại sập", "set": {"dịch vụ": "chết"}}
  ],
  "end": {"ok": false, "text": "Nguyên nhân ban đầu đã hết, mà dịch vụ không dậy nổi"}
}
```

Như người vừa ốm dậy mà bắt chạy marathon ngay.

Trang sản phẩm 42 đang hot. Cache vừa hết hạn, và đúng lúc đó 100 người cùng mở trang. Cả 100 request đều thấy cache trống, và cả 100 cùng chạy xuống DB hỏi **một câu y hệt nhau**.

```timeline
{
  "title": "Cache vừa hết hạn",
  "lanes": ["Request 1", "Request 2", "Request 3", "DB"],
  "mem": {"query đang chạy": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "cache trống"},
    {"lane": 1, "kind": "read", "text": "cache trống"},
    {"lane": 2, "kind": "read", "text": "cache trống"},
    {"lane": 0, "kind": "send", "text": "hỏi sản phẩm 42", "set": {"query đang chạy": 1}},
    {"lane": 1, "kind": "send", "text": "hỏi sản phẩm 42", "set": {"query đang chạy": 2}},
    {"lane": 2, "kind": "send", "text": "hỏi sản phẩm 42", "set": {"query đang chạy": 3}},
    {"lane": 3, "kind": "fail", "text": "làm cùng một việc 3 lần", "note": "Với 5.000 người thì DB gục luôn."}
  ],
  "end": {"ok": false, "text": "Một câu hỏi, trả lời nhiều lần"}
}
```

`singleflight` giải đúng việc này: nhiều người cùng hỏi một câu thì **một người đi hỏi**, những người còn lại đứng chờ rồi dùng chung câu trả lời. Như cả bàn ăn cử một người ra quầy lấy nước.

Trong ba công cụ của chủ đề này, mỗi cái trả lời một câu hỏi khác nhau:

| Công cụ | Câu hỏi |
|---|---|
| `singleflight` | Làm sao để việc **giống nhau** chỉ làm một lần? |
| `errgroup` | Làm sao chạy nhiều việc **khác nhau** cùng lúc và gom lỗi? |
| `sync.Pool` | Làm sao khỏi xin bộ nhớ mới mỗi lần? |

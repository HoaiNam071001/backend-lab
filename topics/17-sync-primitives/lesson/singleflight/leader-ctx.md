```go
v, err, _ := group.Do("product:"+id, func() (any, error) {
    return db.Query(ctx, id)          // ctx của người đến đầu tiên
})
```

Đây là cách dùng `singleflight` hay thấy nhất, và nó có một cái bẫy.

👉 Bấm **Chạy**. Query còn **1**, rất tốt. Nhưng **99 người bị lỗi**.

```timeline
{
  "title": "Người đi lấy nước bỏ về",
  "lanes": ["Người đầu", "Người thứ hai", "singleflight"],
  "mem": {"ctx đang dùng": "chưa có"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "Do(42)", "set": {"ctx đang dùng": "của người đầu"}},
    {"lane": 1, "kind": "wait", "text": "Do(42) … dùng chung"},
    {"lane": 0, "kind": "info", "text": "đóng trình duyệt", "note": "r.Context() của người đầu bị hủy (chủ đề 16)."},
    {"lane": 2, "kind": "fail", "text": "query bị hủy", "set": {"ctx đang dùng": "đã hủy"}},
    {"lane": 1, "kind": "fail", "text": "context canceled", "note": "Người thứ hai không làm gì sai, vẫn ngồi chờ, mà nhận lỗi."}
  ],
  "end": {"ok": false, "text": "Một người đi, tất cả nhận lỗi"}
}
```

Lỗi này rất khó tìm ngoài đời: log ghi `context canceled`, trong khi người dùng bị lỗi không hề hủy gì.

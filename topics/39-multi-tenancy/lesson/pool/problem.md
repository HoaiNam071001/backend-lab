RLS cần biết đang phục vụ khách nào. Ta khai báo bằng `app.tenant`, một biến nằm trên **connection**.

Mà connection thì đi mượn từ pool, dùng xong trả lại cho người khác (chủ đề 5). Như phòng họp dùng chung: người trước viết gì trên bảng mà không xóa thì người sau thấy hết.

```timeline
{
  "title": "Tên khách cũ còn trên connection",
  "lanes": ["Request của khách 10", "Connection", "Request của khách 1"],
  "mem": {"app.tenant": "trống"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "SET app.tenant = 10", "set": {"app.tenant": "10"}},
    {"lane": 0, "kind": "read", "text": "đọc đơn"},
    {"lane": 0, "kind": "info", "text": "trả connection về pool"},
    {"lane": 2, "kind": "info", "text": "mượn đúng connection đó, quên khai báo khách"},
    {"lane": 2, "kind": "read", "text": "đọc đơn"},
    {"lane": 1, "kind": "fail", "text": "trả đơn của khách 10"}
  ],
  "end": {"ok": false, "text": "RLS chạy đúng luật, nhưng nhầm người"}
}
```

Trong bài, cứ 10 request thì có một request quên khai báo: một endpoint mới chưa gắn middleware, hay một job chạy nền.

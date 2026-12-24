200.000 request, mỗi cái 8 span. Lưu hết thì hóa đơn tracing đắt hơn cả server. Nên chỉ giữ **1%**. Nhưng 1% nào?

```timeline
{
  "title": "Tung xúc xắc quá sớm",
  "lanes": ["Request", "Bộ lấy mẫu"],
  "steps": [
    {"lane": 0, "kind": "send", "text": "bắt đầu"},
    {"lane": 1, "kind": "info", "text": "tung xúc xắc: bỏ", "note": "Lúc này chưa ai biết request sẽ thành công hay thất bại."},
    {"lane": 0, "kind": "fail", "text": "3 giây sau: lỗi 500"},
    {"lane": 1, "kind": "fail", "text": "đã bỏ mất rồi"}
  ],
  "end": {"ok": false, "text": "Đúng cái cần xem thì không có"}
}
```

Trong 200.000 request chỉ có 100 cái lỗi. Chính là 100 cái bạn muốn xem.

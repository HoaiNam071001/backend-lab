Người dùng bấm "Xuất báo cáo", chờ lâu quá nên đóng tab. Server của bạn có biết không?

Mặc định là **có**: `net/http` hủy `r.Context()` ngay khi kết nối đứt. Nhưng tín hiệu đó chỉ có ích nếu được **truyền xuống** mọi tầng bên dưới. Chỉ cần một tầng làm đứt dây, phần còn lại cứ chạy tiếp.

Giống như gọi món rồi bỏ về. Phục vụ biết khách đã đi, nhưng không ai báo vào bếp, và bếp vẫn nấu đủ 5 món.

```timeline
{
  "title": "Client bỏ đi nhưng tầng dưới không biết",
  "lanes": ["Client", "Handler", "Repository"],
  "mem": {"r.Context()": "còn sống", "bước thừa": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "GET /report"},
    {"lane": 1, "kind": "info", "text": "gọi repo, bước 1"},
    {"lane": 2, "kind": "ok", "text": "query 1 xong"},
    {"lane": 0, "kind": "fail", "text": "đóng tab", "set": {"r.Context()": "đã hủy"}, "note": "net/http phát hiện kết nối đứt và hủy context."},
    {"lane": 2, "kind": "info", "text": "query 3", "set": {"bước thừa": 1}, "note": "Repository dùng context.Background() nên không nghe thấy gì."},
    {"lane": 2, "kind": "info", "text": "query 4", "set": {"bước thừa": 2}},
    {"lane": 2, "kind": "info", "text": "query 5", "set": {"bước thừa": 3}}
  ],
  "end": {"ok": false, "text": "DB làm việc cho một người đã bỏ đi"}
}
```

**Vì sao nguy hiểm:** hệ thống chậm thì người dùng bấm tải lại nhiều lần. Mỗi lần để lại một việc thừa, làm hệ thống càng chậm hơn. Vòng xoáy này có thể đánh sập cả service.

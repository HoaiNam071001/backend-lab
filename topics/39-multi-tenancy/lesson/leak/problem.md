Phần mềm bán cho nhiều công ty. Mỗi công ty là một **tenant** (khách thuê). Cách rẻ nhất là để tất cả chung bảng, thêm cột `tenant_id`.

Như chung cư: mọi nhà chung một tòa, mỗi nhà có cửa riêng. Ở đây "cửa" là câu `WHERE tenant_id = ...`, và mọi lập trình viên phải nhớ đóng cửa **ở mọi query**.

```timeline
{
  "title": "Bốn câu nhớ, một câu quên",
  "lanes": ["Khách 1", "Ứng dụng", "Database"],
  "steps": [
    {"lane": 0, "kind": "send", "text": "xem đơn hàng"},
    {"lane": 1, "kind": "read", "text": "... WHERE tenant_id = 1"},
    {"lane": 2, "kind": "ok", "text": "50 đơn của khách 1"},
    {"lane": 0, "kind": "send", "text": "xuất Excel"},
    {"lane": 1, "kind": "read", "text": "SELECT * FROM orders", "note": "Tính năng mới, viết vội, review không để ý."},
    {"lane": 2, "kind": "fail", "text": "1.000 đơn của cả 20 khách"}
  ],
  "end": {"ok": false, "text": "Khách 1 tải về dữ liệu của 19 công ty khác"}
}
```

Lỗi này không làm gì chậm, không báo lỗi, test có một khách thì luôn xanh.

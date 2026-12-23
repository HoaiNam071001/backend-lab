Trang danh sách đơn hàng, mỗi đơn hiện kèm các sản phẩm. Code viết rất tự nhiên:

```go
orders := listOrders()              // 1 query
for _, o := range orders {
    o.Items = loadItems(o.ID)       // thêm 1 query cho MỖI đơn
}
```

100 đơn thì **101 query**. Vì vậy lỗi này tên là **N+1**.

Hình dung đi chợ mua 100 món: thay vì cầm danh sách đi một chuyến, bạn chạy về nhà sau mỗi món. Từng món mua rất nhanh, thời gian mất hết ở **đường đi**.

```timeline
{
  "title": "Mỗi query phải đi về một lượt qua mạng",
  "lanes": ["App", "Postgres"],
  "mem": {"lượt đi về": 0, "đơn đã có sản phẩm": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "SELECT * FROM orders", "set": {"lượt đi về": 1}},
    {"lane": 1, "kind": "ok", "text": "trả 100 đơn"},
    {"lane": 0, "kind": "send", "text": "items của đơn 1?", "set": {"lượt đi về": 2}, "note": "App không làm gì khác được, chỉ ngồi chờ mạng."},
    {"lane": 1, "kind": "ok", "text": "5 sản phẩm", "set": {"đơn đã có sản phẩm": 1}},
    {"lane": 0, "kind": "send", "text": "items của đơn 2?", "set": {"lượt đi về": 3}},
    {"lane": 1, "kind": "ok", "text": "5 sản phẩm", "set": {"đơn đã có sản phẩm": 2}, "note": "Còn 98 lượt nữa. DB trả lời từng câu rất nhanh, nên không có query nào bị ghi là chậm."}
  ],
  "end": {"ok": false, "text": "101 lượt đi về để hiện một trang"}
}
```

**Vì sao khó phát hiện:**

- Từng query chỉ mất dưới 1 ms, log query chậm không có gì.
- Ở máy mình, DB nằm cùng máy và bảng có 3 đơn, chạy rất nhanh.
- ORM giấu query đi: `order.Items` trông như đọc một biến.

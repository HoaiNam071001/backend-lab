Trang bán hàng có hai loại request: **thanh toán** (sống còn) và **gợi ý sản phẩm** (có thì vui). Gợi ý phải gọi một dịch vụ khác, và dịch vụ đó vừa bị treo: không lỗi, chỉ là không bao giờ trả lời.

Thanh toán **không hề gọi** dịch vụ gợi ý. Vậy nó có an toàn không?

```timeline
{
  "title": "Chậm nguy hiểm hơn chết",
  "lanes": ["Gợi ý", "Server (50 chỗ)", "Thanh toán"],
  "mem": {"chỗ trống": 50},
  "steps": [
    {"lane": 0, "kind": "send", "text": "300 request mỗi giây"},
    {"lane": 1, "kind": "wait", "text": "mỗi request ngồi chờ mãi", "set": {"chỗ trống": 20}, "note": "Không ai trả chỗ, vì dịch vụ gợi ý không bao giờ trả lời."},
    {"lane": 1, "kind": "wait", "text": "sau 0,17 giây", "set": {"chỗ trống": 0}},
    {"lane": 2, "kind": "wait", "text": "vào … không còn chỗ"},
    {"lane": 2, "kind": "fail", "text": "hết timeout", "note": "Code thanh toán không có lỗi nào."}
  ],
  "end": {"ok": false, "text": "Tính năng phụ kéo sập tính năng chính"}
}
```

"Chỗ" ở đây là bất cứ thứ gì có hạn và dùng chung: worker, connection, bộ nhớ, file descriptor.

Dịch vụ **chết** thì lỗi ngay, trả chỗ ngay. Dịch vụ **chậm** mới giữ chỗ. Như quán ăn: khách gọi món rồi bị từ chối thì đi ngay, khách ngồi chờ món không bao giờ ra thì chiếm bàn cả tối.

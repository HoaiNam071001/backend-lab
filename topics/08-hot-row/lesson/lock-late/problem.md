Không phải lúc nào cũng cần chia ngăn. Đôi khi chỉ cần **đổi thứ tự hai dòng code**.

Đặt hàng gồm ba bước ghi dữ liệu riêng của khách, cộng một bước tăng số đơn của shop. Dữ liệu riêng thì không ai tranh. Dòng của shop thì mọi khách cùng tranh.

```timeline
{
  "title": "Khóa dòng nóng ngay từ đầu",
  "lanes": ["Khách A", "Khách B"],
  "mem": {"khóa dòng shop": "trống"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "UPDATE shops", "set": {"khóa dòng shop": "A"}},
    {"lane": 1, "kind": "wait", "text": "UPDATE shops … chờ"},
    {"lane": 0, "kind": "write", "text": "bước 1 (không ai tranh)"},
    {"lane": 0, "kind": "write", "text": "bước 2 (không ai tranh)"},
    {"lane": 0, "kind": "write", "text": "bước 3 (không ai tranh)", "note": "Ba bước này không cần khóa của shop, nhưng B vẫn phải chờ hết."},
    {"lane": 0, "kind": "unlock", "text": "COMMIT", "set": {"khóa dòng shop": "B"}},
    {"lane": 1, "kind": "lock", "text": "giờ mới tới lượt"}
  ],
  "end": {"ok": false, "text": "Cả transaction bị xếp hàng, dù chỉ một dòng bị tranh"}
}
```

Khóa dòng chỉ được nhả ở `COMMIT`. Vì vậy **lấy khóa lúc nào** quyết định giữ nó bao lâu.

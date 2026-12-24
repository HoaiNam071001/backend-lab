Trang tìm đơn theo email chậm, cần thêm index. `CREATE INDEX` phải đọc hết bảng rồi sắp xếp. Bảng 1 triệu dòng mất cỡ một giây, bảng 500 triệu dòng có thể mất cả giờ.

Trong suốt thời gian đó, lệnh `CREATE INDEX` bình thường giữ khóa `SHARE`: **đọc thì được, ghi thì không**.

```timeline
{
  "title": "CREATE INDEX khi ứng dụng đang ghi",
  "lanes": ["CREATE INDEX", "Khách đặt hàng", "Khách xem hàng"],
  "mem": {"bảng orders": "bình thường"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "khóa SHARE, bắt đầu đọc bảng", "set": {"bảng orders": "cấm ghi"}},
    {"lane": 2, "kind": "ok", "text": "SELECT … vẫn chạy"},
    {"lane": 1, "kind": "wait", "text": "INSERT … chờ"},
    {"lane": 0, "kind": "info", "text": "sắp xếp, ghi index …"},
    {"lane": 1, "kind": "fail", "text": "hết timeout, không đặt được hàng"},
    {"lane": 0, "kind": "unlock", "text": "xong", "set": {"bảng orders": "bình thường"}}
  ],
  "end": {"ok": false, "text": "Trang vẫn xem được, nhưng không ai mua được"}
}
```

Dễ bị lừa vì trang chủ vẫn chạy bình thường. Chỉ có đơn hàng là về 0.

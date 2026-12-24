Đặt một đơn hàng phải đi qua ba dịch vụ, mỗi dịch vụ một database riêng:

1. **Kho** giữ hàng
2. **Ví** trừ tiền
3. **Vận chuyển** tạo vận đơn

Nếu cả ba nằm chung một database thì một `BEGIN ... COMMIT` là xong. Ở đây thì không: khi biết không giao được, **tiền đã trừ và đã commit rồi**. Không `ROLLBACK` được nữa.

```timeline
{
  "title": "Lỗi ở bước cuối, hai bước đầu đã commit",
  "lanes": ["Đơn hàng", "Kho", "Ví", "Vận chuyển"],
  "mem": {"kho": 10, "ví khách": 100},
  "steps": [
    {"lane": 0, "kind": "send", "text": "giữ 1 món"},
    {"lane": 1, "kind": "ok", "text": "COMMIT", "set": {"kho": 9}},
    {"lane": 0, "kind": "send", "text": "trừ 100"},
    {"lane": 2, "kind": "ok", "text": "COMMIT", "set": {"ví khách": 0}},
    {"lane": 0, "kind": "send", "text": "tạo vận đơn"},
    {"lane": 3, "kind": "fail", "text": "địa chỉ ngoài vùng giao", "note": "Kho và ví đã commit ở database của riêng họ. Không ai rollback giúp."}
  ],
  "end": {"ok": false, "text": "Khách mất 100, không có hàng"}
}
```

**Saga** là cách làm: chia việc lớn thành nhiều transaction nhỏ, và với mỗi bước chuẩn bị sẵn một **bước hoàn lại**. Giữ hàng thì có trả hàng. Trừ tiền thì có hoàn tiền.

Như đặt tour: đã đặt khách sạn, đã đặt xe, mà hết vé máy bay. Bạn không quay ngược thời gian được, chỉ có thể gọi từng nơi để **hủy**.

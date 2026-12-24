API trả về `{"id": 1, "amount": 5000000}`. Giờ cần hỗ trợ nhiều loại tiền, nên bạn muốn `{"total": {"value": 5000000, "currency": "VND"}}`. Sạch hơn hẳn.

Trên web thì sửa cả hai đầu cùng lúc là xong. Nhưng app nằm trên **điện thoại của người dùng**, và 60% chưa cập nhật.

```timeline
{
  "title": "Server mới, app cũ",
  "lanes": ["App cũ", "Server vừa deploy", "Màn hình"],
  "steps": [
    {"lane": 0, "kind": "send", "text": "GET /orders/1"},
    {"lane": 1, "kind": "ok", "text": "200, có total, không còn amount"},
    {"lane": 0, "kind": "read", "text": "đọc trường amount... không thấy", "note": "Go, và nhiều ngôn ngữ khác, lặng lẽ điền 0."},
    {"lane": 2, "kind": "fail", "text": "Đơn hàng: 0 đồng"}
  ],
  "end": {"ok": false, "text": "HTTP 200, log sạch, khách hàng hoảng"}
}
```

API đã phát hành như ổ cắm điện trong nhà: đổi hình dạng lỗ cắm thì mọi thiết bị cũ thành vô dụng.

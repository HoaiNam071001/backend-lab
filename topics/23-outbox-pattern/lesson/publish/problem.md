Khách đặt hàng. Bạn phải làm hai việc: **lưu đơn** vào Postgres, và **báo** cho bên giao hàng qua Kafka. Hai hệ thống khác nhau, không có transaction chung.

```timeline
{
  "title": "Lưu rồi, chưa kịp báo",
  "lanes": ["Ứng dụng", "Postgres", "Hàng đợi", "Giao hàng"],
  "steps": [
    {"lane": 0, "kind": "write", "text": "INSERT đơn 7"},
    {"lane": 1, "kind": "ok", "text": "COMMIT"},
    {"lane": 0, "kind": "fail", "text": "server chết"},
    {"lane": 2, "kind": "info", "text": "không nhận được gì"},
    {"lane": 3, "kind": "info", "text": "không biết có đơn 7", "note": "Khách thấy \"đặt hàng thành công\", và chờ mãi."}
  ],
  "end": {"ok": false, "text": "Đơn nằm trong database, không ai giao"}
}
```

Lỗi này tên là **dual write** (ghi hai nơi). Bài dùng Postgres thật, còn hàng đợi là bản thu nhỏ viết bằng Go. Có 200 đơn: vài lần server chết ngay sau COMMIT, vài đơn bị từ chối đúng lúc COMMIT.

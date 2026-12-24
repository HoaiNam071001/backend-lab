Database chính quá tải vì đọc. Thêm một **bản sao** (replica): ghi vào bản chính, đọc từ bản sao. Bản sao chép theo bản chính, thường trễ khoảng 50 ms.

```timeline
{
  "title": "Nhanh hơn cả bản sao",
  "lanes": ["Bạn", "Bản chính", "Bản sao"],
  "mem": {"bản chính": "Nam", "bản sao": "Nam"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "đổi tên thành Hoài Nam"},
    {"lane": 1, "kind": "ok", "text": "COMMIT", "set": {"bản chính": "Hoài Nam"}},
    {"lane": 0, "kind": "read", "text": "tải lại trang"},
    {"lane": 2, "kind": "fail", "text": "trả về: Nam", "note": "Thay đổi còn đang trên đường tới."},
    {"lane": 0, "kind": "retry", "text": "\"ủa, chưa lưu à?\" bấm lưu lần nữa"},
    {"lane": 2, "kind": "info", "text": "giờ mới nhận được", "set": {"bản sao": "Hoài Nam"}}
  ],
  "end": {"ok": false, "text": "Dữ liệu không sai, nhưng người dùng tưởng là mất"}
}
```

Trên máy của bạn không có bản sao, nên lỗi này **chỉ có ở production**.

Bài này mô phỏng 10 phút, 12.000 lần ghi. Mỗi phút bản sao bị **nghẽn 6 giây**: ai đó chạy báo cáo nặng, và độ trễ lên 5 giây.

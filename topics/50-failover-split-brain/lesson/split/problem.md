Ba máy database A, B, C. A là **chính**, nhận mọi lần ghi. Một ngày, dây mạng giữa A và hai máy kia đứt **43 giây**.

A không chết. Nó vẫn chạy, và vẫn có khách kết nối tới. Nhưng B và C không thấy A nữa:

```timeline
{
  "title": "Hai thuyền trưởng",
  "lanes": ["Khách phía A", "Máy A", "Máy B", "Khách phía B"],
  "steps": [
    {"lane": 1, "kind": "info", "text": "đang là chính"},
    {"lane": 1, "kind": "fail", "text": "mạng đứt"},
    {"lane": 2, "kind": "info", "text": "5 giây không thấy A: chắc nó chết, tôi lên thay"},
    {"lane": 0, "kind": "write", "text": "đặt đơn 100"},
    {"lane": 1, "kind": "ok", "text": "đã lưu"},
    {"lane": 3, "kind": "write", "text": "đặt đơn 100 (khách khác)"},
    {"lane": 2, "kind": "ok", "text": "đã lưu"},
    {"lane": 1, "kind": "info", "text": "mạng nối lại", "note": "Hai lịch sử khác nhau, cùng số đơn 100. Chỉ giữ được một."}
  ],
  "end": {"ok": false, "text": "Một nửa số đơn phải bỏ, dù đã báo thành công"}
}
```

Tình trạng này gọi là **split-brain**. Nguyên nhân sâu xa: từ xa nhìn vào, "**chết**" và "**không liên lạc được**" trông giống hệt nhau.

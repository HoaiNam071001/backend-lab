3 giờ chiều, có người chạy nhầm `DROP TABLE orders` trên production. Bảng có 14.500 đơn.

Hai thứ cần phân biệt:

- **Bản chụp** (base backup): cả database tại một thời điểm, ví dụ 2 giờ sáng.
- **WAL**: nhật ký mọi thay đổi, theo đúng thứ tự. Postgres luôn ghi nó, bạn chỉ cần **cất đi**.

```timeline
{
  "title": "Tua lại tới ngay trước khoảnh khắc đó",
  "lanes": ["Bản chụp 2 giờ sáng", "WAL"],
  "mem": {"số đơn": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "dựng lại từ bản chụp", "set": {"số đơn": 10600}},
    {"lane": 1, "kind": "write", "text": "chạy lại 2h → 9h", "set": {"số đơn": 12700}},
    {"lane": 1, "kind": "write", "text": "chạy lại 9h → 14h59", "set": {"số đơn": 14500}},
    {"lane": 1, "kind": "info", "text": "dòng tiếp theo: DROP TABLE"},
    {"lane": 1, "kind": "ok", "text": "DỪNG ở đây"}
  ],
  "end": {"ok": true, "text": "Đủ 14.500 đơn"}
}
```

Khôi phục như vậy gọi là **PITR** (point-in-time recovery): về đúng một thời điểm.

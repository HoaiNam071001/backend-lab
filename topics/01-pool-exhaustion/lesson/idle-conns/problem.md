`database/sql` có hai con số hay bị hiểu nhầm:

- **MaxOpenConns**: tối đa bao nhiêu connection được mở. Mặc định **không giới hạn**.
- **MaxIdleConns**: bao nhiêu connection **rảnh** được giữ lại để dùng tiếp. Mặc định chỉ **2**.

Nhiều người đặt `MaxOpenConns = 50` và quên cái thứ hai. Khi tải đến theo đợt: 50 connection được mở, xong đợt thì 48 cái bị đóng, đợt sau lại mở lại.

```timeline
{
  "title": "MaxOpenConns = 10, MaxIdleConns = 2 (mặc định)",
  "lanes": ["App", "Postgres"],
  "mem": {"đang mở": 0, "tổng số lần mở": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "đợt 1: 10 query", "note": "Cần 10 connection cùng lúc."},
    {"lane": 1, "kind": "info", "text": "mở 10 connection", "set": {"đang mở": 10, "tổng số lần mở": 10}},
    {"lane": 0, "kind": "unlock", "text": "xong, đóng 8", "set": {"đang mở": 2}, "note": "Chỉ được giữ 2 cái rảnh, 8 cái bị đóng."},
    {"lane": 0, "kind": "send", "text": "đợt 2: 10 query"},
    {"lane": 1, "kind": "info", "text": "mở lại 8 cái", "set": {"đang mở": 10, "tổng số lần mở": 18}, "note": "Mỗi lần mở: bắt tay TCP, TLS, xác thực mật khẩu, tạo tiến trình mới bên Postgres."}
  ],
  "end": {"ok": false, "text": "Đợt nào cũng trả giá mở lại 8 connection"}
}
```

Postgres có sẵn hai pha:

```sql
-- Pha 1, ở từng database: "làm xong hết rồi, chờ lệnh"
BEGIN;
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
PREPARE TRANSACTION 'chuyen-1-a';

-- Pha 2: ra lệnh
COMMIT PREPARED 'chuyen-1-a';      -- hoặc ROLLBACK PREPARED
```

Sau `PREPARE`, transaction nằm trên đĩa. Đóng connection hay khởi động lại Postgres nó **vẫn còn**. Database hứa: có lệnh là commit được.

Người điều phối chết thì để lại những transaction đang chờ như vậy. Có một job dọn dẹp thấy chúng treo lâu quá nên hủy hết:

👉 Vẫn còn **3 lần chuyển nửa vời**.

```timeline
{
  "title": "Hủy nhầm một bên đã được quyết định",
  "lanes": ["Người điều phối", "Database A", "Database B", "Job dọn dẹp"],
  "mem": {"A": 100, "B": 0},
  "steps": [
    {"lane": 1, "kind": "info", "text": "PREPARE xong"},
    {"lane": 2, "kind": "info", "text": "PREPARE xong"},
    {"lane": 0, "kind": "send", "text": "COMMIT PREPARED ở A"},
    {"lane": 1, "kind": "ok", "text": "đã commit", "set": {"A": 0}},
    {"lane": 0, "kind": "fail", "text": "chết, chưa kịp ra lệnh cho B"},
    {"lane": 3, "kind": "read", "text": "B treo lâu quá"},
    {"lane": 3, "kind": "write", "text": "ROLLBACK PREPARED ở B", "note": "Đoán. Mà A thì đã commit rồi."}
  ],
  "end": {"ok": false, "text": "Quay lại đúng lỗi ban đầu"}
}
```

Nhìn vào B thì **không thể biết** phải commit hay hủy. Câu trả lời nằm ở chỗ khác.

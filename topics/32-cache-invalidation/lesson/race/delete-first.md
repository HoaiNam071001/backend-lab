"Vậy xóa cache trước cho chắc, rồi mới ghi database."

👉 **4.143 lần**, tệ nhất trong bốn cách.

```timeline
{
  "title": "Vừa xóa xong đã có người nạp lại giá cũ",
  "lanes": ["Người sửa", "Database", "Cache", "Người xem"],
  "mem": {"database": 0, "cache": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "xóa cache", "set": {"cache": "trống"}},
    {"lane": 3, "kind": "read", "text": "cache trống, đọc database: 0"},
    {"lane": 3, "kind": "write", "text": "cất vào cache: 0", "set": {"cache": 0}},
    {"lane": 0, "kind": "write", "text": "database = 1", "set": {"database": 1}}
  ],
  "end": {"ok": false, "text": "Cache giữ giá cũ, vì bước xóa đã qua rồi"}
}
```

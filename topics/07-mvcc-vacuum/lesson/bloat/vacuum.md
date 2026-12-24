```sql
VACUUM accounts;      -- trong bài: chạy sau mỗi lượt sửa
```

```timeline
{
  "title": "VACUUM kịp thì bảng dừng lại",
  "lanes": ["Ứng dụng", "VACUUM"],
  "mem": {"bản đang dùng": 1, "rác": 0, "chỗ trống": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "UPDATE lần 1", "set": {"rác": 1}},
    {"lane": 1, "kind": "ok", "text": "dọn", "set": {"rác": 0, "chỗ trống": 1}},
    {"lane": 0, "kind": "write", "text": "UPDATE lần 2", "set": {"rác": 1, "chỗ trống": 0}, "note": "Bản mới ghi vào đúng chỗ vừa dọn. File không cần lớn thêm."},
    {"lane": 1, "kind": "ok", "text": "dọn", "set": {"rác": 0, "chỗ trống": 1}}
  ],
  "end": {"ok": true, "text": "File đứng yên ở 2 lần kích thước ban đầu"}
}
```

👉 Lần đo mẫu: lên 2.760 KB sau lượt đầu rồi **đứng yên** suốt 19 lượt sau.

Ngoài đời bạn không tự gõ lệnh này. **Autovacuum** làm hộ, khi số rác vượt:

> 50 + 20% số dòng của bảng

Với bảng 100 triệu dòng, 20% nghĩa là 20 triệu bản rác mới dọn. Bảng lớn nên đặt riêng ngưỡng thấp hơn:

```sql
ALTER TABLE accounts SET (autovacuum_vacuum_scale_factor = 0.02);
```

Autovacuum chạy không kịp thì cho nó chạy **mạnh hơn** (`autovacuum_vacuum_cost_limit`), đừng tắt.

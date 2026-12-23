```sql
SELECT id FROM jobs
WHERE status = 'pending'
ORDER BY id LIMIT 1
FOR UPDATE SKIP LOCKED;     -- dòng nào đang bị khóa thì bỏ qua
```

```timeline
{
  "title": "Gặp dòng bị khóa thì lấy dòng kế tiếp",
  "lanes": ["Worker 1", "Worker 2", "Worker 3"],
  "mem": {"job 1": "pending", "job 2": "pending", "job 3": "pending"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "khóa job 1", "set": {"job 1": "W1 giữ"}},
    {"lane": 1, "kind": "lock", "text": "bỏ qua 1, khóa job 2", "set": {"job 2": "W2 giữ"}, "note": "Không chờ, đi tiếp luôn."},
    {"lane": 2, "kind": "lock", "text": "bỏ qua 1, 2, khóa job 3", "set": {"job 3": "W3 giữ"}},
    {"lane": 0, "kind": "ok", "text": "xong, COMMIT", "set": {"job 1": "done"}}
  ],
  "end": {"ok": true, "text": "Ba worker làm ba job khác nhau cùng lúc"}
}
```

**Ý tưởng:** ở siêu thị, quầy nào đang có khách thì sang quầy khác, không đứng xếp hàng sau lưng.

Lần đo mẫu: 80 job, 80 lượt chạy, 8 job chạy cùng lúc, 182 ms.

| Ưu | Nhược |
|---|---|
| Worker chết thì khóa tự nhả, job tự quay lại hàng đợi | Mỗi job đang chạy chiếm một connection và một transaction mở |
| Code rất ngắn | Job chạy vài phút thì transaction mở vài phút, cản vacuum (chủ đề 07) |

**Dùng khi:** job ngắn, dưới vài giây.

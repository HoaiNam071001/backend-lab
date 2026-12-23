```sql
BEGIN;
SELECT id FROM jobs WHERE status = 'pending' ORDER BY id LIMIT 1 FOR UPDATE;
-- chạy job
UPDATE jobs SET status = 'done' WHERE id = 1;
COMMIT;
```

`FOR UPDATE` khóa dòng ngay lúc đọc, nên hết trùng. Nhưng có vấn đề mới:

```timeline
{
  "title": "Mọi worker đều nhắm vào job đầu tiên",
  "lanes": ["Worker 1", "Worker 2", "Worker 3"],
  "mem": {"job 1": "pending", "job 2": "pending", "job 3": "pending"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "khóa job 1, đang chạy"},
    {"lane": 1, "kind": "wait", "text": "muốn job 1 … chờ", "note": "Job 2 và 3 đang rảnh, nhưng ORDER BY LIMIT 1 luôn chỉ vào job 1."},
    {"lane": 2, "kind": "wait", "text": "muốn job 1 … chờ"}
  ],
  "end": {"ok": false, "text": "3 worker nhưng chỉ 1 người làm việc"}
}
```

👉 Bấm **Chạy**. Không trùng job nào, nhưng cao nhất chỉ **1 job** chạy cùng lúc. 8 worker mất 925 ms, ngang với 1 worker.

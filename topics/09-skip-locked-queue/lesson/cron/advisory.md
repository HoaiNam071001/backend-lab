```go
tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(9001)").Scan(&got)
if !got {
    return nil      // có người đang làm rồi
}
sendDailyReport()
tx.Commit(ctx)      // khóa tự nhả
```

Trông rất hợp lý, nhưng 👉 bấm **Chạy**: vẫn gửi **3 lần**!

```timeline
{
  "title": "Đồng hồ lệch nhau 100 ms, gửi báo cáo mất 50 ms",
  "lanes": ["Instance 1", "Instance 2"],
  "mem": {"khóa 9001": "trống", "đã gửi": 0},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "lấy khóa", "set": {"khóa 9001": "I1"}},
    {"lane": 0, "kind": "send", "text": "gửi báo cáo", "set": {"đã gửi": 1}},
    {"lane": 0, "kind": "unlock", "text": "nhả khóa", "set": {"khóa 9001": "trống"}, "note": "Sau 50 ms."},
    {"lane": 1, "kind": "lock", "text": "lấy khóa: được!", "set": {"khóa 9001": "I2"}, "note": "Tới sau 100 ms, thấy cửa trống. Không có gì cho biết việc đã làm xong."},
    {"lane": 1, "kind": "send", "text": "gửi báo cáo", "set": {"đã gửi": 2}}
  ],
  "end": {"ok": false, "text": "Khóa chỉ chặn hai người làm CÙNG LÚC, không nhớ việc đã làm hay chưa"}
}
```

Đặt **Đồng hồ lệch nhau** = 0 thì bản này đúng. Vì vậy test thường qua, lên production mới lỗi.

```go
jobs := make(chan Job)
for range 50 {                  // đúng 50 worker
    wg.Go(func() {
        for j := range jobs {   // hết việc (channel đóng) thì tự nghỉ
            callService(j)
        }
    })
}
for _, j := range all {
    jobs <- j                   // mọi worker đang bận thì chờ ở đây
}
close(jobs)
wg.Wait()
```

```timeline
{
  "title": "2 worker, 3 việc",
  "lanes": ["Người giao việc", "Worker 1", "Worker 2"],
  "mem": {"đang gọi dịch vụ": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "giao việc 1"},
    {"lane": 1, "kind": "info", "text": "làm việc 1", "set": {"đang gọi dịch vụ": 1}},
    {"lane": 0, "kind": "send", "text": "giao việc 2"},
    {"lane": 2, "kind": "info", "text": "làm việc 2", "set": {"đang gọi dịch vụ": 2}},
    {"lane": 0, "kind": "wait", "text": "giao việc 3 … chờ", "note": "Không worker nào rảnh. Người giao việc phải đứng chờ."},
    {"lane": 1, "kind": "ok", "text": "xong việc 1", "set": {"đang gọi dịch vụ": 1}},
    {"lane": 1, "kind": "info", "text": "làm việc 3", "set": {"đang gọi dịch vụ": 2}}
  ],
  "end": {"ok": true, "text": "Không bao giờ có quá 2 việc chạy cùng lúc"}
}
```

**Ý tưởng:** thuê đúng 50 nhân viên. Nhiều việc đến mấy thì cũng chỉ 50 người làm.

| Ưu | Nhược |
|---|---|
| Số goroutine cố định | Nhiều code hơn, phải nhớ `close(jobs)` |
| Worker giữ được đồ dùng lại (buffer, connection riêng) | |

**Dùng khi:** có luồng việc chạy mãi, ví dụ đọc từ Kafka hoặc hàng đợi.

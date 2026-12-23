Mỗi lần xử lý một batch, bạn bật 4 worker đọc việc từ channel:

```go
func processBatch(items []Item) {
    jobs := make(chan Item)
    for range 4 {
        go func() {
            for it := range jobs { handle(it) }
        }()
    }
    for _, it := range items { jobs <- it }
    // chờ đủ kết quả rồi return
}
```

Mọi item đều được xử lý, kết quả đúng. Nhưng `for it := range jobs` chỉ dừng khi channel **bị đóng**, và không ai đóng nó cả.

Giống như thuê 4 người theo ngày, hết việc bạn về mà quên bảo họ nghỉ. Hôm sau lại thuê thêm 4 người mới.

```timeline
{
  "title": "Không ai đóng channel",
  "lanes": ["processBatch", "Worker"],
  "mem": {"worker đang sống": 0},
  "steps": [
    {"lane": 0, "kind": "info", "text": "batch 1: bật 4 worker", "set": {"worker đang sống": 4}},
    {"lane": 1, "kind": "ok", "text": "làm xong mọi việc"},
    {"lane": 0, "kind": "ok", "text": "return", "note": "Hàm kết thúc, kết quả đúng."},
    {"lane": 1, "kind": "wait", "text": "range jobs … chờ việc tiếp", "note": "Worker không biết là hết việc rồi."},
    {"lane": 0, "kind": "info", "text": "batch 2: bật 4 worker", "set": {"worker đang sống": 8}}
  ],
  "end": {"ok": false, "text": "Sau 100 batch: 400 worker ngồi chờ những channel không ai dùng"}
}
```

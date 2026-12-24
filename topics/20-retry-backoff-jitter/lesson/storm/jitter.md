```go
max := min(time.Second, 50*time.Millisecond << attempt)
time.Sleep(rand.N(max))                       // ngẫu nhiên từ 0 tới max
```

**Jitter** là thêm ngẫu nhiên vào thời gian chờ. Lấy ngẫu nhiên trên cả khoảng như trên gọi là **full jitter**.

```timeline
{
  "title": "Cùng số lần retry, khác thời điểm",
  "lanes": ["Client 1", "Client 2", "Client 3", "Server"],
  "mem": {"đã phục vụ": 0},
  "steps": [
    {"lane": 3, "kind": "fail", "text": "từ chối cả ba"},
    {"lane": 1, "kind": "retry", "text": "chờ 8 ms", "set": {"đã phục vụ": 1}},
    {"lane": 0, "kind": "retry", "text": "chờ 21 ms", "set": {"đã phục vụ": 2}, "note": "Mỗi người tới một lúc khác nhau, server làm kịp."},
    {"lane": 2, "kind": "retry", "text": "chờ 43 ms", "set": {"đã phục vụ": 3}}
  ],
  "end": {"ok": true, "text": "Server luôn có việc, không lúc nào bị dồn"}
}
```

👉 Lần đo mẫu: **cả 500 người** được phục vụ, người cuối sau khoảng 1,3 giây. Đợt retry đông nhất chỉ còn khoảng 150 thay vì 480.

Khác biệt với bản trước chỉ là `rand.N(...)`.

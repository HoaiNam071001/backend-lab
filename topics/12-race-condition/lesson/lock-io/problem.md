Mutex đúng, nhưng **đặt khóa sai chỗ** có thể biến service chạy song song thành service xếp hàng một người một.

Tình huống rất hay gặp: handler HTTP gọi database hoặc API khác (mất vài ms), rồi cập nhật một biến thống kê hay cache dùng chung. Người viết khóa cả hàm cho "an toàn":

```go
func handle(req Request) {
    mu.Lock()
    defer mu.Unlock()
    user := db.GetUser(req.UserID)   // 5 ms, trong lúc này KHÔNG AI khác vào được
    stats[user.Plan]++
}
```

```timeline
{
  "title": "3 request, khóa bao cả lời gọi DB 5 ms",
  "lanes": ["Request 1", "Request 2", "Request 3"],
  "mem": {"khóa": "trống", "đồng hồ": "0 ms"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "Lock()", "set": {"khóa": "R1 giữ"}},
    {"lane": 1, "kind": "wait", "text": "chờ khóa…"},
    {"lane": 2, "kind": "wait", "text": "chờ khóa…", "note": "Request 2 và 3 đến cùng lúc nhưng phải đứng chờ."},
    {"lane": 0, "kind": "info", "text": "gọi DB 5 ms", "set": {"đồng hồ": "5 ms"}, "note": "R1 giữ khóa suốt thời gian chờ DB, dù lúc này nó không chạm vào biến dùng chung nào."},
    {"lane": 0, "kind": "unlock", "text": "stats++, Unlock()", "set": {"khóa": "trống"}},
    {"lane": 1, "kind": "lock", "text": "Lock(), gọi DB 5 ms", "set": {"khóa": "R2 giữ", "đồng hồ": "10 ms"}},
    {"lane": 1, "kind": "unlock", "text": "Unlock()", "set": {"khóa": "trống"}},
    {"lane": 2, "kind": "lock", "text": "Lock(), gọi DB 5 ms", "set": {"khóa": "R3 giữ", "đồng hồ": "15 ms"}},
    {"lane": 2, "kind": "unlock", "text": "Unlock()", "set": {"khóa": "trống"}}
  ],
  "end": {"ok": false, "text": "Request 3 mất 15 ms thay vì 5 ms. 200 request thì request cuối mất 1 giây."}
}
```

Ở production, triệu chứng thường là: CPU thấp, DB rảnh, nhưng **độ trễ p99 tăng vọt khi lưu lượng tăng**. Ai nhìn dashboard cũng thấy hệ thống "không bận" mà vẫn chậm.

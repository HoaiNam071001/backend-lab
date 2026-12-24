Mỗi khách được gọi API **100 lần mỗi phút**. Bạn có 8 server phía sau load balancer. Bộ đếm nên để ở đâu?

```timeline
{
  "title": "Hai server cùng đọc một con số",
  "lanes": ["Server 1", "Redis", "Server 2"],
  "mem": {"đã dùng": 99},
  "steps": [
    {"lane": 0, "kind": "read", "text": "GET: 99, còn 1 lượt"},
    {"lane": 2, "kind": "read", "text": "GET: 99, còn 1 lượt"},
    {"lane": 0, "kind": "write", "text": "SET 100, cho qua", "set": {"đã dùng": 100}},
    {"lane": 2, "kind": "write", "text": "SET 100, cho qua", "set": {"đã dùng": 100}, "note": "Hai request qua, mà bộ đếm chỉ tăng một."}
  ],
  "end": {"ok": false, "text": "Lọt request, và bộ đếm không hề biết"}
}
```

Bài này dùng một **Redis thu nhỏ viết bằng Go**: làm từng lệnh một, mỗi lệnh mất một vòng mạng, giống Redis thật ở đúng hai điểm quan trọng cho bài. Nhờ vậy bạn không cần cài gì.

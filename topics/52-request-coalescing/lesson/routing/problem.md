Bài trước gộp rất đẹp, trong **một** tiến trình. Production có 50 server đứng sau load balancer, và `singleflight` ở server 1 không biết gì về server 2.

```timeline
{
  "title": "Mỗi server gộp một nẻo",
  "lanes": ["Load balancer", "Server 1", "Server 2 ... 50", "Database"],
  "mem": {"query cùng lúc": 0},
  "steps": [
    {"lane": 0, "kind": "send", "text": "rải 2.000 request/s đều ra 50 server"},
    {"lane": 1, "kind": "read", "text": "gộp 40 request thành 1 query", "set": {"query cùng lúc": 1}},
    {"lane": 2, "kind": "read", "text": "mỗi server cũng 1 query", "set": {"query cùng lúc": 50}},
    {"lane": 3, "kind": "wait", "text": "50 query cho cùng một câu hỏi, có 10 chỗ"}
  ],
  "end": {"ok": false, "text": "Tăng số server lại làm database mệt thêm"}
}
```

Như 50 lớp cùng hỏi văn phòng một câu. Mỗi lớp đã cử một đại diện, vẫn thành 50 người xếp hàng.

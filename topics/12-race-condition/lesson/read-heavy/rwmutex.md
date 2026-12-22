```go
var rw sync.RWMutex

// đọc: nhiều người cùng giữ RLock một lúc được
rw.RLock()
v := cfg[key]
rw.RUnlock()

// ghi: Lock độc chiếm, chờ mọi người đọc ra hết
rw.Lock()
cfg[key] = v
rw.Unlock()
```

```timeline
{
  "title": "RWMutex: người đọc đi chung, người ghi đi riêng",
  "lanes": ["Đọc 1", "Đọc 2", "Ghi"],
  "mem": {"đang đọc": 0, "đang ghi": "không"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "RLock()", "set": {"đang đọc": 1}},
    {"lane": 1, "kind": "lock", "text": "RLock()", "set": {"đang đọc": 2}, "note": "Người đọc thứ hai vào luôn, không phải chờ."},
    {"lane": 2, "kind": "wait", "text": "Lock() … chờ", "note": "Người ghi phải đợi mọi người đọc ra hết."},
    {"lane": 0, "kind": "unlock", "text": "RUnlock()", "set": {"đang đọc": 1}},
    {"lane": 1, "kind": "unlock", "text": "RUnlock()", "set": {"đang đọc": 0}},
    {"lane": 2, "kind": "lock", "text": "được Lock", "set": {"đang ghi": "có"}},
    {"lane": 2, "kind": "unlock", "text": "Unlock()", "set": {"đang ghi": "không"}}
  ],
  "end": {"ok": true, "text": "Đọc song song được, ghi vẫn an toàn"}
}
```

**Điều bất ngờ:** khi mỗi lần đọc rất ngắn (chỉ tra một key), RWMutex **gần như không nhanh hơn** Mutex. Lý do: mỗi `RLock` vẫn phải cộng một bộ đếm dùng chung, và 8 nhân CPU tranh nhau đúng ô nhớ đó.

Đặt tham số **"Số khóa đọc trong mỗi lần giữ khóa" = 50** rồi chạy lại. Lúc này đoạn đọc đủ dài, RWMutex nhanh hơn Mutex khoảng 3–4 lần (đo trên M1 Pro).

**Dùng khi:** đoạn đọc **dài** (duyệt nhiều phần tử, tính toán trong lúc đọc) và ghi ít.

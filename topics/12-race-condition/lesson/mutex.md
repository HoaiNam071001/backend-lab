```go
var (
    mu sync.Mutex
    c  int64
)

// trong mỗi goroutine:
mu.Lock()     // chỉ một goroutine được vào đây tại một thời điểm
tmp := c
c = tmp + 1
mu.Unlock()   // nhả khóa, goroutine tiếp theo mới được vào
```

```timeline
{
  "title": "Có mutex: B phải chờ A làm xong",
  "lanes": ["Goroutine A", "Goroutine B"],
  "mem": {"c": 5, "khóa": "trống"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "mu.Lock()", "set": {"khóa": "A giữ"}, "note": "A lấy được khóa."},
    {"lane": 1, "kind": "wait", "text": "mu.Lock() … chờ", "note": "B muốn vào nhưng khóa đang bận: B bị cho ngủ, không tốn CPU."},
    {"lane": 0, "kind": "read", "text": "đọc c → 5"},
    {"lane": 0, "kind": "write", "text": "ghi c = 6", "set": {"c": 6}},
    {"lane": 0, "kind": "unlock", "text": "mu.Unlock()", "set": {"khóa": "trống"}, "note": "A nhả khóa, runtime đánh thức B."},
    {"lane": 1, "kind": "lock", "text": "được khóa", "set": {"khóa": "B giữ"}},
    {"lane": 1, "kind": "read", "text": "đọc c → 6", "note": "B đọc sau khi A ghi xong, nên thấy 6."},
    {"lane": 1, "kind": "write", "text": "ghi c = 7", "set": {"c": 7}},
    {"lane": 1, "kind": "unlock", "text": "mu.Unlock()", "set": {"khóa": "trống"}}
  ],
  "end": {"ok": true, "text": "c = 7: đúng. Cái giá là B phải đứng chờ."}
}
```

**Ý tưởng:** biến đoạn "đọc rồi ghi" thành **vùng găng** (critical section). Ai đến sau phải đứng chờ người trước làm xong.

Code bên trong vẫn y như bản lỗi, kể cả có `Gosched()`. Chỉ thêm khóa bao quanh là đủ để đúng.

| Ưu | Nhược |
|---|---|
| Bảo vệ được cả một đoạn logic, nhiều biến cùng lúc | Chậm hơn atomic khoảng 2 lần khi nhiều goroutine tranh nhau |
| Dễ đọc, dễ hiểu | Quên `Unlock` là treo cả chương trình. Nên viết `defer mu.Unlock()` |

**Dùng khi:** có từ hai biến phải đổi cùng nhau, hoặc logic kiểu "kiểm tra rồi mới làm" (còn hàng thì trừ kho).

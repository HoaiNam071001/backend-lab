```go
mu.Lock();  shared = next; mu.Unlock()       // ghi
mu.RLock(); c := shared;   mu.RUnlock()      // đọc
```

👉 **0 lần** đọc rách. Nhưng chỉ đọc được **2 triệu lần** thay vì 66 triệu.

`RWMutex` cho nhiều người đọc cùng lúc, nghe như không ai chờ ai. Thực tế mỗi lần `RLock` vẫn phải sửa một bộ đếm dùng chung, và các nhân CPU giành nhau ô nhớ đó.

| Ưu | Nhược |
|---|---|
| Quen thuộc, đọc hay sửa từng phần đều được | Đọc cực nhiều thì chính khóa là điểm nghẽn |

**Dùng khi:** dữ liệu được sửa từng phần (một `map` chung chẳng hạn), hoặc giữ khóa đủ lâu để việc cho đọc song song có ý nghĩa.

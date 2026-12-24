```go
v, err, _ := group.Do(key, func() (any, error) {
    return db.Query(...)
})
```

Trên mỗi server, người đầu tiên đi tính, những người sau **chờ chung kết quả đó**.

👉 Nhiều nhất **5 câu** cùng lúc, bằng số server.

Không cần Redis, không cần khóa, thêm vài dòng. Với phần lớn hệ thống, thế này là đủ. (Chi tiết ở chủ đề 17 và 52.)

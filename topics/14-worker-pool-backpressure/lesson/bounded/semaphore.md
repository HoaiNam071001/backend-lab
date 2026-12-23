```go
sem := make(chan struct{}, 50)     // 50 vé
for _, j := range all {
    sem <- struct{}{}              // lấy vé, hết vé thì chờ
    wg.Go(func() {
        defer func() { <-sem }()   // trả vé
        callService(j)
    })
}
wg.Wait()
```

**Ý tưởng:** không có nhân viên cố định, chỉ có 50 tấm vé. Mỗi việc một goroutine mới, nhưng phải có vé mới được vào.

**Chi tiết quan trọng:** lấy vé **trước** khi tạo goroutine. Nếu lấy vé bên trong goroutine, vẫn có 2.000 goroutine được tạo ra rồi ngồi chờ.

| Ưu | Nhược |
|---|---|
| Ngắn, dễ thêm vào code có sẵn | Phải tự xử lý lỗi và hủy |
| Có thể đổi thành vé có trọng số (`golang.org/x/sync/semaphore`): việc nặng lấy nhiều vé | |

**Dùng khi:** giới hạn một đoạn code nhỏ, hoặc nhiều nơi cùng dùng chung một giới hạn.

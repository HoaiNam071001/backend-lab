```go
for _, it := range items {
    jobs <- it
}
close(jobs)        // báo: hết việc rồi
```

**Ý tưởng:** đóng channel là cách báo "không còn gì nữa" cho **mọi** người đang đọc cùng lúc. `for range` tự kết thúc sau khi đọc hết phần còn lại.

**Quy tắc:** bên **gửi** đóng, không phải bên nhận. Gửi vào channel đã đóng sẽ panic, mà chỉ bên gửi mới biết mình còn gửi nữa hay không.

Có nhiều bên gửi thì chờ tất cả xong rồi mới đóng:

```go
go func() { wg.Wait(); close(jobs) }()
```

| Ưu | Nhược |
|---|---|
| Đơn giản, làm hết việc rồi mới nghỉ | Không dừng giữa chừng được |

**Nhớ trường hợp lỗi:** nếu vòng gửi `return` sớm thì `close` bị bỏ qua. Viết `defer close(jobs)` cho chắc.

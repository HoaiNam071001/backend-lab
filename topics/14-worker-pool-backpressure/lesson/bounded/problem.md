Cần gửi thông báo cho 2.000 khách hàng. Trong Go, chạy song song dễ đến mức chỉ thêm một chữ:

```go
for _, c := range customers {
    go notify(c)          // 2.000 goroutine cùng lúc
}
```

Goroutine rất rẻ, 2.000 cái không làm Go mệt. Nhưng **thứ ở đầu bên kia** thì mệt: dịch vụ gửi thông báo chỉ chịu được 50 lời gọi cùng lúc.

Giống như gọi 2.000 người tới một quán ăn 50 chỗ vào cùng một phút. Quán không phục vụ nhanh hơn, chỉ có hỗn loạn.

**Hậu quả ở production:**

- Database: connection pool cạn (chủ đề 01).
- API bên ngoài: trả `429 Too Many Requests`, có khi khóa luôn tài khoản của bạn.
- Chính máy bạn: hết file descriptor (`too many open files`), hoặc hết bộ nhớ nếu mỗi việc giữ một buffer lớn.

Mục tiêu: chạy song song, nhưng **có giới hạn** (bounded concurrency).

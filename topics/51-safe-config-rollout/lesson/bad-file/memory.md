```go
next, err := validate(file)
if err != nil {
    alert(err)
    return            // giữ bản đang chạy
}
active = next
```

👉 Tốt hơn nhiều: 50/50 server vẫn sống khi file hỏng tới, và **có báo động ngay** phút đó. Nhưng tổng kết vẫn chỉ **83,3%**.

Đọc nhật ký ở phút 10: có một đợt deploy, 20 server khởi động lại. RAM trống trơn, bản tốt đã mất, trên mạng chỉ có bản hỏng. 20 server đó **không lên được** nữa.

Thử đổi **Server khởi động lại** thành 1: 99,2%. Số server mất đúng bằng số server khởi động lại. Mà lúc có sự cố, phản xạ của mọi người lại chính là... khởi động lại.

```go
for {
    if err := call(); err == nil { return }
    // lỗi thì gọi lại ngay
}
```

👉 Bấm **Chạy**. Lần đo mẫu: server nhận hơn **900.000 request** từ 500 client, và chỉ phục vụ được **20 người**. 480 người bỏ cuộc.

Server không hề hỏng. Nó chết chìm trong việc từ chối.

Đây là chuyện có thật: tháng 9/2025, dashboard của Cloudflare gọi lại API liên tục khi gặp lỗi và làm chính API đó không dậy nổi hơn một giờ (trang Sự cố thật).

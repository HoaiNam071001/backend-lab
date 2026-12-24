```go
for r := range queue {
    if time.Since(r.arrived) + expectedWork > patience {
        continue              // không kịp nữa: bỏ, khỏi làm
    }
    handle(r)
}
```

**Ý tưởng:** trước khi làm, hỏi "làm xong thì còn ai nhận không?". Bỏ một request gần như không tốn gì, nên server nhanh chóng đi tới người còn đang chờ.

👉 **1.115 khách** được phục vụ, gấp 4 lần, cùng số worker. Không có việc nào làm thừa.

Phải tính cả **thời gian làm việc**. Chỉ kiểm tra "đã quá hạn chưa" thì sẽ nhận những request còn 5 ms, làm mất 20 ms, và lại trễ.

**Server biết hạn của client bằng cách nào?** gRPC tự gửi deadline kèm mỗi lời gọi. HTTP thì tự gửi một header, hoặc server tự đặt hạn cho từng API.

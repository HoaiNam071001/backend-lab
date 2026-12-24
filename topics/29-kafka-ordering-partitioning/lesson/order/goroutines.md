Đã gửi kèm key là mã đơn, nên mọi sự kiện của một đơn nằm chung partition. Nhưng consumer muốn nhanh:

```go
for msg := range partition {
    go handle(msg)       // ← ở đây
}
```

👉 Vẫn sai **47 đơn**.

Kafka giao đúng thứ tự, rồi **code của bạn** xáo tung lên. Lỗi này hay lọt qua review, vì phần cấu hình Kafka hoàn toàn đúng.

Nó còn một lỗi nữa: báo "đã đọc tới đây" trong khi vài goroutine chưa xong. Chết lúc đó là mất message.

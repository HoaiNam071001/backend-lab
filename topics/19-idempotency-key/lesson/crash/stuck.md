```go
if row.response == nil {
    return 409, "đang xử lý"
}
```

👉 Bấm **Chạy**. Tiền đã trừ, còn client gọi lại 5 lần đều nhận `409`. Người "đang xử lý" đã chết từ lâu, sẽ không ai xử lý tiếp.

An toàn cho tiền, nhưng khách bị kẹt vĩnh viễn và phải có người vào sửa DB bằng tay.

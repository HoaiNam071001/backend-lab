```go
if len(queue) >= size/2 && !r.Payment {
    return 503                // bắt đầu đông: thôi nhận việc phụ
}
if len(queue) >= size { return 503 }
```

**Ý tưởng:** nửa sau của hàng đợi chỉ dành cho thanh toán. Hệ thống căng dần thì bỏ dần, từ thứ ít quan trọng nhất.

👉 **100% thanh toán**, và vẫn làm được 38% thống kê bằng phần sức còn dư.

| Ưu | Nhược |
|---|---|
| Thêm đúng một dòng `if` | Thanh toán vẫn xếp chung hàng, phải chờ thống kê đứng trước |
| Mở rộng cho nhiều mức dễ dàng | |

p99 của thanh toán là 94 ms.

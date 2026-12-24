```go
if err != nil {
    targets = lastKnown               // dùng danh sách cũ
}
...
metricsDB := discover("metrics-db")   // kho số liệu cũng tìm qua registry
```

👉 Vẫn **0%**. Nhật ký cho thấy trớ trêu: đo được **600 số liệu** nhưng không có chỗ ghi.

Bạn đã cắt một sợi dây và còn quên một sợi. Phụ thuộc ẩn thường ở những chỗ này:

- Kho số liệu, DNS nội bộ, chứng chỉ TLS.
- Trang đăng nhập của dashboard, dùng SSO của chính công ty.
- Kênh gửi cảnh báo, chạy trên cùng cụm máy.

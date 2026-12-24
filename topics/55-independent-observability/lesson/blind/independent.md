```go
if err != nil {
    targets = lastKnown
}
metricsDB := "10.0.9.5:9090"          // địa chỉ cố định, máy riêng, không qua registry
```

👉 **100%** số liệu. Người trực được gọi ngay, và 2 phút sau dashboard cho thấy: **registry chết trước**, các dịch vụ khác chết theo sau.

Đo theo danh sách hơi cũ thì có thể sót server vừa bật. Không sao: thà thiếu một ít còn hơn mù hoàn toàn. Vẫn là "bản tốt cuối cùng" của chủ đề 51.

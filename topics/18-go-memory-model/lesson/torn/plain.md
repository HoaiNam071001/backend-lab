```go
var shared Config

shared = next            // người ghi
c := shared              // người đọc
```

👉 Bấm **Chạy**. Lần đo mẫu, trong 300 ms: 66 triệu lần đọc, trong đó hơn **500.000 lần** thấy `host` của bản này ghép với `port` của bản khác.

Tỉ lệ dưới 1%. Ở ngoài đời, cấu hình đổi vài lần mỗi ngày chứ không phải hàng triệu lần mỗi giây, nên lỗi có thể nằm im hàng tháng rồi mới xuất hiện một lần, không ai tái hiện được.

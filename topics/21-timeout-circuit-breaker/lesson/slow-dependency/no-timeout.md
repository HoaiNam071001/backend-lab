```go
resp, err := http.Get("http://recommend/...")    // http.DefaultClient: không có timeout
```

👉 Bấm **Chạy**. Chỉ **8% thanh toán** thành công, và 8% đó là những người tới trước khi server đầy.

`http.DefaultClient` của Go **không có timeout**. Rất nhiều sự cố bắt đầu từ đúng dòng code này.

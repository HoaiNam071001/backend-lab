### Cần nhớ

- Không chuyển mã trace thì tracing chỉ là log đắt tiền.
- Nhìn vào **thời gian riêng**, đừng nhìn tổng thời gian.
- Nhìn cây để thấy cả những thứ vô lý: gọi lần lượt thứ có thể gọi song song, hay 50 thanh giống hệt nhau (N+1 query, chủ đề 3).

### Hay đứt ở đâu?

- Gửi qua Kafka: phải tự đặt mã trace vào header của message
- `go func()` với `context.Background()`: mất context là mất trace
- Một dịch vụ cũ ở giữa không chuyển tiếp header

### Trong dự án thật

Dùng **OpenTelemetry**, đừng tự viết như bài này. Bọc một lần là mọi request có trace:

```go
handler = otelhttp.NewHandler(mux, "don-hang")
client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
```

Nhớ ghi mã trace vào **log**. Từ một dòng log lỗi nhảy thẳng sang cả cây.

### Câu hỏi phỏng vấn hay gặp

- Trace, metric và log khác nhau thế nào? Khi nào dùng cái nào?
- Mã trace đi từ dịch vụ này sang dịch vụ kia bằng cách nào?

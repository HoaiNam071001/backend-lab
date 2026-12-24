```go
targets, err := registry.List()       // mỗi phút hỏi lại
if err != nil {
    targets = nil                     // không hỏi được thì thôi
}
for _, t := range targets { scrape(t) }
```

👉 **0%** số liệu trong suốt 30 phút. Không ai được gọi dậy.

20 dịch vụ vẫn chạy và vẫn sẵn sàng trả số liệu ở địa chỉ cũ. Chỉ là không ai tới hỏi.

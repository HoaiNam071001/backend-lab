```go
balance := sum(events)
if balance < 100 { return errNotEnough }
insert(event{-100})
```

👉 Cả **10 người** đều rút được. Số dư **−500**.

Ai cũng có kiểm tra trước khi rút. Nhưng ai cũng kiểm tra trên cùng một danh sách sự kiện cũ. Đây là write skew ở chủ đề 6, chỉ đổi áo.

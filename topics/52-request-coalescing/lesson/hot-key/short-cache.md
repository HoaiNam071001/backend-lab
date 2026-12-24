```go
if v, ok := cache.Get(channelID); ok {     // còn hạn 200 ms
    return v
}
v := group.Do(channelID, loadAndCache)
```

👉 Chỉ còn **7 query** cho 3.000 request.

Cache 200 ms nghe vô nghĩa, nhưng với 2.000 request/giây thì mỗi lần nạp phục vụ được 400 người. Key càng nóng, cache ngắn càng có lợi.

Giữ singleflight bên cạnh cache: không có nó, mỗi lần cache hết hạn lại có một đám cùng lao vào database (chủ đề 31).

Đổi lại: người dùng có thể thấy dữ liệu cũ tới 200 ms. Với tin nhắn thì không ai để ý. Với số dư thì phải nghĩ lại.

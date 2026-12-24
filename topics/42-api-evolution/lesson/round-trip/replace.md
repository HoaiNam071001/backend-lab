```go
var next Profile
json.NewDecoder(r.Body).Decode(&next)   // trường không gửi thì thành ""
store.Save(id, next)
```

👉 Cả 200 người đổi số thành công, và **120 người** mất số liên lạc khẩn cấp. Không ai thấy lỗi gì, cho tới ngày cần gọi số đó.

Theo đúng chuẩn thì `PUT` nghĩa là "thay toàn bộ", nên server làm đúng, app cũng làm đúng. Kết hợp lại thì mất dữ liệu.

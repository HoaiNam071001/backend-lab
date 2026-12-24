```go
rules := parse(file)
if len(rules) > maxRules {
    panic("too many rules")     // "chuyện này không bao giờ xảy ra"
}
```

👉 **50%** request được phục vụ trong giờ đó. Suốt 30 phút file hỏng, cả 50 server chết.

Panic hợp lý khi **code** sai. Nhưng file này là **dữ liệu từ bên ngoài**, phải đối xử như dữ liệu người dùng nhập: lúc nào cũng có thể sai.

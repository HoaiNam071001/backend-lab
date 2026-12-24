```go
aad := []byte("accounts.balance|" + userID)      // cột nào, dòng nào
box := gcm.Seal(nonce, nonce, plain, aad)

plain, err := gcm.Open(nil, nonce, box, aad)     // AAD khác là lỗi
```

👉 `cipher: message authentication failed`. Server biết ngay có chuyện.

**AAD** (dữ liệu kèm theo được xác thực) không bị mã hóa và cũng không cần lưu lại. Nó giống tên người nhận ghi trên phong bì niêm phong: bỏ thư đúng người thì mở được, tráo sang người khác thì niêm phong vỡ.

Lúc giải mã, `userID` phải lấy từ **dòng đang đọc**, đừng lấy từ một cột mà kẻ xấu cũng sửa được luôn cùng lúc.

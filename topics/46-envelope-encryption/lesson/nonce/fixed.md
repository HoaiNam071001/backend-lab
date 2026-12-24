```go
nonce := make([]byte, 12)        // toàn số 0, lần nào cũng vậy
box := gcm.Seal(nil, nonce, plain, nil)
```

👉 Đọc nhật ký: kẻ xấu lấy ra nguyên văn **số thẻ và mã PIN**, chỉ bằng phép XOR.

Kẻ xấu biết trước nội dung một bản kiểu gì? Rất dễ: tự tạo tài khoản rồi tự nhập một ghi chú.

Còn một dấu hiệu nhận ra từ bên ngoài: cùng nội dung thì ra **cùng bản mã**. Nhìn vào database là biết hai người có cùng số dư.

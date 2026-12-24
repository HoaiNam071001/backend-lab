```go
mac := hmac.New(sha256.New, secret)
mac.Write(body)                        // chỉ ký body
```

👉 Sửa số tiền, sửa người nhận: bị chặn. Nhưng **3/5** vẫn lọt. Mở nhật ký:

```
LỌT: đổi đường dẫn → POST /transfer/schedule-daily
LỌT: đổi query → POST /transfer?currency=USD
LỌT: đổi method → DELETE /transfer
```

Nội dung không đổi một chữ, chữ ký vẫn đúng, mà ý nghĩa khác hẳn: chuyển một lần thành **chuyển hằng ngày**, 10 đồng thành 10 đô la.

**Những gì không ký là những gì kẻ xấu được tự do sửa.**

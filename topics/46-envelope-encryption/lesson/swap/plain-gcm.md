```go
box := gcm.Seal(nonce, nonce, []byte("9000000000"), nil)
//                                                   ↑ bỏ trống
```

👉 Kẻ xấu có **9 tỷ đồng** mà không phá được mã nào.

AES-GCM đảm bảo bản mã **không bị sửa**. Nó không biết bản mã này **thuộc về ai**.

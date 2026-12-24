```go
nonce := make([]byte, gcm.NonceSize())
rand.Read(nonce)                              // crypto/rand, không phải math/rand
box := gcm.Seal(nonce, nonce, plain, nil)     // ghép nonce vào đầu, để lúc mở còn biết
```

👉 Kẻ xấu làm đúng phép tính cũ và chỉ ra **rác**. Con số vài phần trăm "lộ" là các ký tự trùng do ngẫu nhiên.

Nonce **không cần bí mật**, chỉ cần không lặp lại. Vì vậy cứ để ngay đầu bản mã.

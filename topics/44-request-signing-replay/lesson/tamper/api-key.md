```go
if r.Header.Get("X-Api-Key") != secretKey { return 401 }
```

👉 Bấm **Chạy**. **5/5** bản bị sửa lọt qua.

API key là mật khẩu gửi kèm **mỗi** request. Lộ một request là lộ key, và có key thì viết được request mới tùy ý. Trong khi đó với HMAC, bí mật **không bao giờ đi qua mạng**.

**API key vẫn ổn khi:** chỉ đọc dữ liệu, rủi ro thấp, và bạn đổi key được dễ dàng.

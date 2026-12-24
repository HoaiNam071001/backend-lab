```go
dek := dekOf(tenantID)                 // một data key cho mỗi khách hàng
```

👉 Chỉ **20** data key, chưa tới 1 KB.

Vì sao không luôn dùng mỗi tài liệu một khóa? Vì mỗi lần mở phong bì là một lần **gọi mạng tới KMS**: tốn vài mili giây, tốn tiền, và có giới hạn số lần mỗi giây. Khóa theo khách hàng thì mở một lần rồi giữ tạm trong RAM vài phút.

Đổi lại, lộ một khóa thì mất cả 100 tài liệu của khách đó.

Có thêm một món quà: khách yêu cầu xóa sạch dữ liệu thì chỉ cần **hủy data key của họ**. Mọi bản sao, kể cả trong backup, thành rác không đọc được. Gọi là **crypto-shredding**.

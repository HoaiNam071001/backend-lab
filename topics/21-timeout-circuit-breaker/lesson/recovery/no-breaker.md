```go
resp, err := dependency.Call(ctx)     // lỗi thì thôi, request sau lại gọi
```

👉 Bấm **Chạy** rồi mở nhật ký. Dịch vụ sập lại **9 lần**, cứ dậy là gục. Trong 1.199 lời gọi không lời gọi nào thành công, dù nguyên nhân ban đầu đã hết từ giây thứ 0,5.

Ngoài đời, người trực sẽ phải **cắt toàn bộ truy cập bằng tay**, chờ dịch vụ ấm lên, rồi mở lại từ từ. Bước cuối cùng cho ta cách làm việc đó tự động.

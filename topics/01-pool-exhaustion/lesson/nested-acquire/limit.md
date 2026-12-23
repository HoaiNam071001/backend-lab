```go
gate := make(chan struct{}, poolSize-1)

gate <- struct{}{}          // xin vào
defer func() { <-gate }()   // xong thì ra
// ... từ đây mới được đụng DB
```

**Ý tưởng:** chỉ cho tối đa `poolSize - 1` request vào cùng lúc. Trường hợp xấu nhất mỗi người giữ 1, vẫn còn dư 1 connection. Một người lấy được cái dư đó, làm xong và trả cả hai, rồi tới người khác.

Lần đo mẫu: cả 10 request xong, p99 khoảng 94 ms, chậm hơn cách truyền `tx` (66 ms) vì các request phải thay nhau dùng connection dư.

| Ưu | Nhược |
|---|---|
| Không phải sửa code bên trong | Dễ sai: nếu có chỗ cần 3 connection thì công thức phải đổi |
| | Mọi chỗ dùng pool đều phải đi qua cổng này |

**Dùng khi:** hàm con là thư viện không sửa được, hoặc cần chặn sự cố trước khi sửa gốc.

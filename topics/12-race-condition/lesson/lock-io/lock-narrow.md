```go
result := callService()   // gọi song song, không giữ khóa
mu.Lock()
stats[k]++                // khóa chỉ bao đúng chỗ chạm biến dùng chung
mu.Unlock()
```

**Ý tưởng:** khóa càng **hẹp** càng tốt. Chỉ khóa quanh những dòng thật sự đọc hoặc ghi dữ liệu dùng chung. Mọi I/O (DB, HTTP, file, gửi channel có thể chặn) để ngoài khóa.

Lần đo trên máy M1 Pro: 200 request xong sau khoảng **6 ms**, nhanh hơn khoảng 190 lần, chỉ nhờ dời một dòng code.

**Cẩn thận:** dời I/O ra ngoài khóa nghĩa là giữa lúc đọc và lúc ghi, người khác có thể đã đổi dữ liệu. Nếu logic là "đọc, gọi API, rồi ghi dựa trên cái đã đọc", thì lại quay về bài toán race của bài cơ bản. Khi đó cần kiểm tra lại sau khi lấy khóa, hoặc dùng version (chủ đề 13).

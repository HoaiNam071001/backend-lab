```go
server := servers[hash(channelID) % len(servers)]   // cùng kênh thì về cùng server
```

👉 Kênh nóng chỉ do **một** server phụ trách. 72 query, p99 **21 ms**, y như bài 1. Thêm server cũng không đổi.

Đây là thứ Discord đã làm: thêm một lớp **data service** ở giữa, định tuyến theo kênh, và gộp ở đó.

`hash % n` ở đây là để dễ đọc. Thật thì dùng consistent hashing (chủ đề 40), để thêm bớt server không làm mọi kênh đổi chỗ.

Hỏi: một server ôm hết 2.000 request/giây có quá tải không? Thường là không. Nó chỉ phát lại một kết quả có sẵn trong RAM, việc này rẻ hơn query rất nhiều. Nhưng phải biết giới hạn đó ở đâu.

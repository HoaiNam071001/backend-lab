```go
insertEvent(e)
// chết ở đây
updateBalance(e)
```

👉 23 lần chết, bảng đọc **thiếu 230**. Cả **10 trên 10** tài khoản hiện sai.

Mỗi lần chết mất một lần cập nhật. Sai số chỉ tăng chứ không tự hết. Đây là dual write ở chủ đề 20.

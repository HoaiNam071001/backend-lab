```go
queue = append(queue, r)      // nhận hết, làm dần
```

👉 Bấm **Chạy** rồi mở nhật ký:

```
t =  2.0 s: máy 1 hỏng phần cứng. Mỗi máy còn lại nhận 340/s
t =  7.0 s: máy 2 hết RAM vì hàng đợi quá dài. Còn 2 máy
t =  7.0 s: máy 3 hết RAM ...
t =  7.0 s: máy 4 hết RAM vì hàng đợi quá dài. Còn 0 máy
```

Trong mô phỏng ba máy giống hệt nhau nên chết cùng lúc. Ngoài đời chúng chết lần lượt, máy sau nhanh hơn máy trước.

Có **5 giây** từ lúc máy đầu hỏng tới lúc mất hết. Không người trực nào kịp làm gì, nên phản ứng phải nằm sẵn trong code.

Đổi **Tải so với sức cả cụm** thành 70 rồi chạy lại: không sao cả, vì ba máy vẫn gánh đủ.

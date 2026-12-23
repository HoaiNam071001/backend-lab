```go
func (r *Repo) Load(id int) (Report, error) {
    return r.db.QueryRow(context.Background(), ...)   // cắt đứt dây ở đây
}
```

`context.Background()` là context gốc, **không bao giờ** bị hủy. Thường xuất hiện khi hàm cũ không có tham số `ctx`, và người viết điền tạm cho xong.

👉 Bấm **Chạy**. Lần đo mẫu: 50 request, **150 bước thừa**, server còn bận thêm gần 200 ms sau khi mọi client đã đi.

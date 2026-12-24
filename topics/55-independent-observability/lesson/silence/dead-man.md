Đảo ngược lại: thay vì "có chuyện thì kêu", thì **"mỗi phút phải nói tôi còn sống"**. Một dịch vụ bên ngoài ngồi nghe:

```go
// trong hệ thống giám sát
for range time.Tick(time.Minute) {
    http.Get("https://dịch-vụ-bên-ngoài/ping/abc123")
}
// Bên ngoài: 3 phút không nghe thấy gì thì gọi điện.
```

👉 **3 trên 3.** Gọi là **dead man's switch**: như cần gạt trên tàu hỏa, người lái phải giữ tay liên tục, buông ra thì tàu tự dừng.

Im lặng giờ có nghĩa là **có chuyện**, thay vì không có chuyện. Dịch vụ ngồi nghe phải nằm **ngoài** hệ thống của bạn, không thì lại quay về bài 1.

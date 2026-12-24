Đổi sự kiện cũ sang hình dạng mới **ngay ở cửa vào**, trước khi code nghiệp vụ nhìn thấy:

```go
if s.Version == 1 {
    d.Amount *= 1000 // bản 1 ghi bằng nghìn đồng
}
```

👉 Ra đúng **5.000.000 đồng**.

Bước này gọi là **upcast**. Dữ liệu trên đĩa không đổi, chỉ cách đọc thay đổi. Phần code còn lại chỉ cần biết đúng một hình dạng.

Có bản 3 thì viết thêm hàm đổi 2 → 3, rồi nối: 1 → 2 → 3. Không phải viết 1 → 3.

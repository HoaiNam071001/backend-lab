```go
func build(ctx context.Context) error {
    for _, part := range parts {
        render(part)          // có ctx trong tay nhưng không ai nhìn tới
    }
    return nil
}
```

Chữ ký hàm có `ctx`, review nhanh sẽ tưởng là đúng. Nhưng `ctx` **không tự dừng** được gì. Go không có cách nào ngắt một goroutine từ bên ngoài; code phải tự kiểm tra.

👉 Bấm **Chạy**: kết quả y hệt bản `Background()`.

Hay gặp ở vòng lặp tính toán, đọc file lớn, hoặc khi dùng `time.Sleep` thay vì chờ kèm `ctx`.

```go
offset := page * size
pool.Query(ctx, "... ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2", size, offset)
```

`OFFSET` đếm **vị trí**, mà vị trí của mọi bài thay đổi khi có bài mới ở đầu danh sách.

👉 Bấm **Chạy**. Lần đo mẫu: 200 bài, cứ sang trang thì có 3 bài mới, kết quả **33 bài bị lặp**.

Đổi chiều lại, nếu bài bị **xóa** giữa hai trang thì danh sách co lên và một số bài bị sót. Bạn có thể sửa thí nghiệm để thử (gợi ý trong README của chủ đề).

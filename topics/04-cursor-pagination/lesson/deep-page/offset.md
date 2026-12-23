```sql
SELECT id FROM posts ORDER BY created_at DESC, id DESC LIMIT 20 OFFSET 270000;
```

Kế hoạch chạy thật:

```
Limit (rows=20)
  Buffers: shared hit=1 read=1037
  ->  Index Only Scan using posts_feed on posts (rows=270020)
```

**Đọc ra điều gì:** có index hẳn hoi, nhưng vẫn phải đi qua 270.020 mục để trả về 20.

👉 Bấm **Chạy**, rồi đổi **Trang nằm ở vị trí** và chạy lại. Lần đo mẫu với 300.000 bài:

| Vị trí | Trang phải đọc |
|---|---|
| 1% | 15 |
| 10% | 119 |
| 50% | 578 |
| 90% | 1.038 |

Vài trang đầu rất nhanh, nên lúc phát triển không ai nhận ra.

Thí nghiệm này còn **nhẹ tay**: query chỉ lấy `id` nên đọc mỗi index là đủ. Nếu lấy thêm cột khác, mỗi bài bị bỏ qua còn phải mở cả bảng.

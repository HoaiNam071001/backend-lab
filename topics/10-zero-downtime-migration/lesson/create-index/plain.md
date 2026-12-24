```sql
CREATE INDEX orders_email ON orders (email);
```

👉 Bấm **Chạy**. Lần đo mẫu: index mất 875 ms để tạo, và một lệnh `INSERT` phải chờ **887 ms**, tức là trọn thời gian đó. Ứng dụng chỉ ghi được 42 dòng.

Chờ lâu bao nhiêu là tỉ lệ với **cỡ bảng**. Thử 3 triệu dòng để thấy.

**Vẫn dùng được khi:** bảng mới tạo, bảng nhỏ, hoặc đang trong giờ bảo trì. Nó nhanh hơn bản `CONCURRENTLY` và chạy được trong transaction.

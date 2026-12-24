```sql
CREATE INDEX ON orders (tenant_id, created_at);
```

Index giờ xếp theo khách trước, trong mỗi khách xếp theo thời gian. Nhảy thẳng tới đúng ngăn, đọc từ cuối ngăn.

👉 Khách lớn **4 trang**, khách nhỏ **5 trang**. Với 1 triệu đơn vẫn y nguyên **4 và 5**.

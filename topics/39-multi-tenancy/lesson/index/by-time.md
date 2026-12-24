```sql
CREATE INDEX ON orders (created_at);
```

👉 Khách lớn đọc **4 trang**. Khách nhỏ đọc **4.000 trang**, tức là gần như cả bảng, mất 12 ms.

Đổi **Tổng số đơn** thành 1.000.000: khách nhỏ đọc **18.802 trang**, mất 123 ms. Khách nhỏ không có thêm đơn nào. Họ chậm đi vì **người khác** lớn lên.

Vì vậy đo thời gian trung bình sẽ không thấy gì: phần lớn request là của khách lớn, và chúng rất nhanh.

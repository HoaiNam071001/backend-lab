```sql
ALTER TABLE views ALTER COLUMN n TYPE bigint;
```

👉 Bấm **Chạy**. Lần đo mẫu, 500.000 dòng: ứng dụng đứng hẳn **1.184 ms**. Kết quả vẫn đúng, không mất dữ liệu.

Thời gian đứng tăng đều theo số dòng. Nhân lên cho bảng 500 triệu dòng thì là khoảng 20 phút, và đó là khi mọi thứ nằm trong RAM.

Lệnh này còn cần thêm đĩa trống bằng cỡ bảng, vì nó chép ra file mới trước khi bỏ file cũ.

**Vẫn dùng được khi:** bảng nhỏ, hoặc loại đổi không cần viết lại, ví dụ `varchar(50)` thành `varchar(200)` hay thành `text`.

```sql
SELECT o.id, o.customer, i.name
FROM orders o
LEFT JOIN items i ON i.order_id = o.id
ORDER BY o.id;
```

**Ý tưởng:** để DB ghép luôn, chỉ **1 query**. Kết quả có một dòng cho mỗi sản phẩm, code gộp các dòng cùng `o.id` lại.

| Ưu | Nhược |
|---|---|
| Ít lượt nhất | Thông tin đơn bị lặp lại ở mỗi sản phẩm, tốn băng thông nếu đơn có nhiều cột lớn |
| Lọc và sắp xếp được theo cả hai bảng | `LIMIT 20` sẽ đếm **sản phẩm**, không phải đơn |
| | JOIN hai bảng con cùng lúc sẽ ra kết quả sai, xem bài tiếp theo |

Dùng `LEFT JOIN`, không phải `JOIN`: với `JOIN`, đơn chưa có sản phẩm sẽ biến mất khỏi danh sách.

**Dùng khi:** quan hệ một-một (đơn và khách hàng), hoặc một bảng con với ít cột.

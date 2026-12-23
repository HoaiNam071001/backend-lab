Hệ thống có 200.000 đơn, chỉ 1% đang chờ xử lý (`pending`). Worker liên tục hỏi:

```sql
SELECT id, created_at FROM orders
WHERE status = 'pending'
ORDER BY created_at LIMIT 20;
```

Index bình thường `(status, created_at)` trả lời nhanh. Vậy vấn đề ở đâu?

Index đó chứa **cả 198.000 đơn đã xong**, những dòng worker không bao giờ tìm. Giống như giữ mục lục cho mọi cuốn sách từng có trong thư viện, trong khi bạn chỉ cần danh sách sách đang mượn.

Cái giá của index thừa:

- **Mỗi lần INSERT, UPDATE phải sửa cả index.** Ghi chậm hơn.
- Tốn đĩa, và quan trọng hơn là tốn **bộ nhớ đệm**, đẩy dữ liệu có ích ra ngoài.
- Vacuum và backup lâu hơn.

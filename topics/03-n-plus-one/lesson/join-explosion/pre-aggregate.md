```sql
SELECT sum(i.total), sum(p.total)
FROM orders o
JOIN (SELECT order_id, sum(price)  AS total FROM items    GROUP BY order_id) i ON i.order_id = o.id
JOIN (SELECT order_id, sum(amount) AS total FROM payments GROUP BY order_id) p ON p.order_id = o.id;
```

**Ý tưởng:** cộng từng bảng con về **đúng một dòng cho mỗi đơn** trước. Ghép một dòng với một dòng thì không nhân lên được nữa.

| Ưu | Nhược |
|---|---|
| Đúng, vẫn một query | Câu SQL dài hơn |
| Lọc được theo tổng, ví dụ đơn còn nợ tiền | |

Nếu có thể có đơn chưa thanh toán lần nào, dùng `LEFT JOIN` cùng `coalesce(p.total, 0)`, nếu không đơn đó sẽ biến mất khỏi báo cáo.

**Dùng khi:** cần so sánh hoặc lọc theo các tổng ngay trong SQL.

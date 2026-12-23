```sql
SELECT sum(i.price), sum(p.amount), count(*)
FROM orders o
JOIN items i    ON i.order_id = o.id
JOIN payments p ON p.order_id = o.id;
```

👉 Bấm **Chạy**. Tiền hàng ra 15.000 (gấp 3, vì mỗi đơn có 3 lần thanh toán). Đã trả ra 10.500 (gấp 5, vì mỗi đơn có 5 sản phẩm).

**Đừng chữa bằng `SUM(DISTINCT i.price)`.** Hai sản phẩm cùng giá 10 sẽ chỉ được tính một lần, lại sai kiểu khác.

Ngoài sai số, DB còn phải tạo ra rất nhiều dòng thừa: 50 sản phẩm × 20 lần thanh toán là 1.000 dòng cho **một** đơn.

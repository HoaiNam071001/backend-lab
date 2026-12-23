Vừa học xong N+1, bạn gom hết vào một câu JOIN. Báo cáo cần tổng tiền hàng và tổng đã thanh toán:

```sql
SELECT sum(i.price), sum(p.amount)
FROM orders o
JOIN items i    ON i.order_id = o.id
JOIN payments p ON p.order_id = o.id;
```

Câu này chạy nhanh, không lỗi, và **sai số tiền**.

Một đơn có 2 sản phẩm và 2 lần thanh toán. JOIN ghép **mọi** sản phẩm với **mọi** lần thanh toán:

| Sản phẩm | Giá | Thanh toán | Số tiền |
|---|---|---|---|
| Áo | 10 | lần 1 | 7 |
| Áo | 10 | lần 2 | 7 |
| Quần | 10 | lần 1 | 7 |
| Quần | 10 | lần 2 | 7 |

Tiền hàng thật là 20 nhưng `sum` ra **40**. Đã trả 14 nhưng `sum` ra **28**. Mỗi bên bị nhân lên theo số dòng của bên kia.

**Vì sao nguy hiểm:** khi test, mỗi đơn thường có đúng một lần thanh toán nên kết quả đúng. Chỉ những đơn trả góp mới sai, và sai âm thầm trong báo cáo doanh thu.

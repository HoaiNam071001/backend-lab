```sql
SELECT sum(amount) FROM entries WHERE account_id = 1;
```

👉 Luôn đúng, nhưng đọc **1.911 trang** cho một con số. Thử tăng **Số bút toán** lên 1.000.000: **6.370 trang**. Tài khoản dùng càng lâu, mở app càng chậm.

Đã có index chứa sẵn cả `amount` rồi, nên không phải thiếu index. Đơn giản là quá nhiều số để cộng.

Dù vậy, câu này là **sự thật gốc**. Giữ nó lại để kiểm tra các cách nhanh hơn.

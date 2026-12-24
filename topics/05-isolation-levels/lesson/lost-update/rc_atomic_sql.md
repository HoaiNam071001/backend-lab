```sql
UPDATE accounts SET balance = balance + 10 WHERE id = 1;
```

Không đọc ra ngoài nữa. Database tự đọc và ghi trong một câu, và luôn cộng vào giá trị mới nhất.

👉 Sai 0 vòng, không lỗi, không thử lại. Làm được cách này thì **luôn chọn cách này**.

```sql
SELECT * FROM outbox WHERE id > $1 ORDER BY id;
```

👉 100 đơn, **50 đơn không được gửi**: đúng tất cả những đơn COMMIT chậm.

Bài này xếp cho lần nào cũng gặp. Ngoài đời thì vài nghìn đơn mới sót một, và không có gì báo lỗi.

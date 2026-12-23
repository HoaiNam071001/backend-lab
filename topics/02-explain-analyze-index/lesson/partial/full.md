```sql
CREATE INDEX ON orders (status, created_at);
```

Query vẫn nhanh: chỉ 23 trang. Nếu chỉ nhìn `EXPLAIN` thì không thấy gì sai.

👉 Bấm **Chạy** và nhìn **Số dòng trong index**: 200.000 dòng, 6 MB, để phục vụ 2.000 đơn pending. 99% index không ai dùng.

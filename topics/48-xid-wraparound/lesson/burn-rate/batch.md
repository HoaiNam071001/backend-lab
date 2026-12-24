```sql
INSERT INTO messages SELECT ... ;   -- 1.000 dòng mỗi câu
```

👉 3.000 dòng, **3 số**. Cùng tốc độ ghi, giờ cần hơn 24.000 ngày mới hết nửa vòng.

Lô 50 dòng thôi cũng đã khá: 60 số, tức là 1.215 ngày.

Muốn bỏ qua dòng trùng mà không cần savepoint thì dùng `ON CONFLICT DO NOTHING`: một câu lệnh, một số.

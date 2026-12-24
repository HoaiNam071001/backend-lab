```sql
SELECT name FROM doctors WHERE on_call FOR UPDATE;
```

Khóa **mọi dòng đã dựa vào để quyết định**, không chỉ dòng sắp sửa. Bob đứng chờ Alice xong, đọc lại thấy còn 1 người.

👉 Sai 0 vòng, không cần thử lại.

Điểm yếu: chỉ khóa được dòng **đang có**. Nếu luật là "chưa ai đặt phòng này" thì không có dòng nào để khóa. Khi đó dùng ràng buộc `UNIQUE` hoặc `EXCLUDE`, hoặc `SERIALIZABLE`.

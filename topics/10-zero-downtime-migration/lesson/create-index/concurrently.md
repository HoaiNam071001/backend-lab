```sql
CREATE INDEX CONCURRENTLY orders_email ON orders (email);
```

**Ý tưởng:** đọc bảng **hai lần** thay vì khóa. Lần đầu dựng index từ dữ liệu hiện có, lần hai bổ sung những gì vừa được ghi trong lúc đó. Người ghi không bị chặn.

👉 Lần đo mẫu: index mất 949 ms, nhưng `INSERT` chờ lâu nhất chỉ **6 ms**, và ứng dụng ghi được 4.457 dòng trong lúc đó.

| Ưu | Nhược |
|---|---|
| Không chặn ghi | Tốn công gấp đôi, lâu hơn trên bảng lớn và bận |
| | Không chạy được bên trong `BEGIN ... COMMIT` |
| | Hỏng giữa chừng thì để lại index `INVALID` |

**Index `INVALID` là cái bẫy lớn nhất:** query không dùng nó, nhưng mỗi lần ghi vẫn phải cập nhật nó. Luôn kiểm tra sau khi tạo:

```sql
SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid;
```

Có thì `DROP INDEX CONCURRENTLY` rồi tạo lại. Hai nguyên nhân hay gặp: tạo index `UNIQUE` mà dữ liệu có trùng, và lệnh bị ngắt giữa chừng.

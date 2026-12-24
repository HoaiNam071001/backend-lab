### Cần nhớ

- XID tính theo **transaction có ghi**, cộng cả **savepoint có ghi**.
- Ghi theo lô vừa nhanh hơn (chủ đề 10) vừa tiết kiệm XID.
- `SELECT ... FOR UPDATE` cũng tốn số, vì khóa dòng là ghi lên dòng.

### Đo tốc độ đốt của bạn

```sql
SELECT now(), pg_snapshot_xmax(pg_current_snapshot());
-- chạy lại sau 1 phút, lấy hiệu hai số
```

Câu này chỉ xem, không tiêu số nào. Lấy 2,1 tỷ chia cho tốc độ đó là biết bạn có bao nhiêu ngày.

### Vì sao công ty lớn lo chuyện này

Bảng càng to thì freeze càng lâu, mà ghi càng nhiều thì hạn càng ngắn. Hai đường đó cắt nhau là có sự cố. Tách bảng thành partition (chủ đề 9) giúp nhiều: partition cũ freeze một lần là xong, không phải đọc lại nữa.

### Câu hỏi phỏng vấn hay gặp

- Savepoint có tốn transaction ID không?
- Hệ thống ghi 5.000 transaction mỗi giây. Bao lâu thì phải lo về wraparound?

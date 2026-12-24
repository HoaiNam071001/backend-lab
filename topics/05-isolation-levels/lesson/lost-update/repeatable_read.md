```sql
BEGIN ISOLATION LEVEL REPEATABLE READ;
```

Cả transaction nhìn vào **một ảnh chụp** duy nhất. Lúc B ghi, Postgres thấy dòng đó đã bị người khác sửa sau khi B chụp ảnh, nên hủy B với lỗi `40001`.

👉 Sai 0 vòng, có **20 lỗi 40001** và 20 lần thử lại.

Thử đổi **Số lần thử lại** thành 0: sai lại **20 trên 20**. Postgres chỉ báo "không được", còn làm lại là việc của **bạn**. Và phải làm lại **từ câu đọc đầu tiên**, không phải chỉ câu ghi.

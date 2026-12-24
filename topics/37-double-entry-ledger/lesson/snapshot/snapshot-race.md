```sql
UPDATE accounts SET (snap_id, snap_balance) =
    (SELECT max(id), sum(amount) FROM entries WHERE account_id = 1);
```

👉 Chỉ đọc **5 trang**. Và thiếu **500.000 đồng** của Lan, vĩnh viễn.

Hai câu đều đúng riêng lẻ. Sai ở giả định ngầm: "id nhỏ hơn mốc thì đã được tính". Số tự tăng được phát lúc `INSERT`, còn dòng chỉ hiện ra lúc `COMMIT`. Hai thứ tự này **không giống nhau**.

Dùng `created_at` thay cho id cũng dính y hệt, vì `now()` là giờ **bắt đầu** transaction.

Rất khó thấy khi test: phải có hai người ghi chồng lên nhau đúng lúc job chụp chạy. Lỗi này cũng hay gặp ở mọi job kiểu "lấy các dòng có id lớn hơn lần trước" để đồng bộ dữ liệu.

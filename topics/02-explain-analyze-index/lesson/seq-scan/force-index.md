```sql
SET enable_seqscan = off;     -- cấm planner dùng seq scan
SET enable_bitmapscan = off;
```

Index `(status, created_at)` xếp theo thời gian, còn các dòng trong bảng nằm theo thứ tự khác. Mỗi mục trong index dẫn tới một trang khác nhau, nên cứ nhảy qua nhảy lại, có trang bị mở hàng chục lần.

👉 Bấm **Chạy**. Lần đo mẫu: **198.761 lượt trang**, trong khi cả bảng chỉ có 3.637 trang. Chậm hơn seq scan khoảng 4 lần dù mọi thứ đã nằm sẵn trong bộ nhớ. Nếu phải đọc từ đĩa thì còn tệ hơn nhiều.

**Đừng dùng hai thiết lập này ở production.** Chúng chỉ để thử nghiệm: "nếu ép dùng index thì có nhanh hơn không?"

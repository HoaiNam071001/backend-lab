Bạn tạo index trên `status`, rồi chạy:

```sql
SELECT sum(total) FROM orders WHERE status = 'done';
```

`EXPLAIN` lại ghi `Seq Scan`. Postgres hỏng à? Không, nó đang chọn **đúng**.

99% số đơn là `done`. Hãy tưởng tượng cần đọc 99% một cuốn sách. Cách nào nhanh hơn?

- Tra mục lục, mở trang 512, quay lại mục lục, mở trang 7, quay lại mục lục...
- Đọc từ đầu đến cuối, bỏ qua vài trang không cần.

Index chỉ có lợi khi bạn cần **một phần nhỏ** của bảng. Planner ước lượng phần đó lớn hay nhỏ dựa vào thống kê do `ANALYZE` thu thập, rồi chọn cách rẻ hơn.

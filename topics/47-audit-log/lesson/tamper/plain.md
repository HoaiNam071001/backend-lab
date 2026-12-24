```sql
CREATE TABLE audit (id bigint, actor text, action text);
```

👉 **0 trên 4.** Bảng bình thường không có gì để so sánh, nên không câu hỏi nào trả lời được "dòng này có bị sửa không".

Có người bảo id bị khuyết thì biết là có xóa. Không chắc: số tự tăng của Postgres vốn hay có lỗ, vì transaction bị hủy vẫn tiêu mất số.

Mỗi đêm, tự động lấy bản backup mới nhất, **khôi phục thật** ra một máy tạm, rồi hỏi nó vài câu:

```sql
SELECT count(*) FROM orders;                    -- có gần bằng production không?
SELECT max(created_at) FROM orders;             -- dòng mới nhất có phải của hôm qua không?
```

👉 Phát hiện **24 trên 24**.

Không cần nghĩ trước xem có thể hỏng kiểu gì. Khôi phục được là được, không là không.

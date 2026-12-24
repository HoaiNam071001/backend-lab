```sql
ALTER TABLE users ADD COLUMN phone text;
```

👉 Bấm **Chạy**. Lần đo mẫu: request chờ lâu nhất **1.424 ms**, gần bằng thời gian còn lại của báo cáo. Trong 1,4 giây đó cả ứng dụng chỉ làm được 113 request.

Tăng **Báo cáo chạy trong** lên 5.000 ms: ứng dụng đứng gần 5 giây. Ở production, "báo cáo" có thể là một câu của đội dữ liệu chạy 20 phút, hoặc `idle in transaction` bị bỏ quên từ hôm qua (chủ đề 07).

**Vì sao staging không phát hiện được:** ở đó không ai chạy báo cáo đúng lúc bạn migrate.

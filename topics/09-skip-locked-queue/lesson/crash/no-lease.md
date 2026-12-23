```sql
UPDATE jobs SET status = 'running' WHERE id = (... SKIP LOCKED) RETURNING id;
```

Nhận job đúng cách, không trùng, nhưng `running` là đường một chiều: chỉ chính worker đó mới đổi được sang `done`.

👉 Bấm **Chạy**. 20 job, cứ 5 job thì worker chết một lần: **4 job kẹt**.

Ở production, dấu hiệu là có người hỏi "sao đơn này mãi chưa có hóa đơn", rồi bạn phải vào DB sửa tay.

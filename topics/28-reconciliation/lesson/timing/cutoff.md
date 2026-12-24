Chỉ so những giao dịch **đủ cũ**, và tìm bên kia **không giới hạn** ngày:

```sql
SELECT o.id FROM ours o
WHERE o.created_at < now() - interval '30 minutes'
  AND NOT EXISTS (SELECT 1 FROM theirs t WHERE t.id = o.id);
```

👉 **5 cảnh báo, 5 cái thật**, 0 báo nhầm.

Đổi lại, biết chậm hơn 30 phút. Chọn khoảng chờ dài hơn hẳn độ trễ bình thường: bên kia trễ tối đa 15 phút thì chờ 30.

Phần chưa đủ cũ không bị bỏ. Lần chạy sau sẽ tới lượt nó.

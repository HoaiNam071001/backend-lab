```sql
-- nhận lệnh hoàn:
UPDATE wallets SET balance = balance + 100 WHERE id = $1
```

👉 **30 khách được hoàn hai lần**. Mỗi người lời 100, cửa hàng chịu.

Để ý là nhóm "hoàn tới trước" lại **không sai**: cộng trước rồi trừ sau, tổng vẫn bằng 0. Phép cộng trừ không quan tâm thứ tự, nó chỉ sợ bị làm **hai lần**.

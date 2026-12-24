```sql
CREATE TABLE inbox (message_id text PRIMARY KEY);

BEGIN;
INSERT INTO inbox VALUES ($1) ON CONFLICT DO NOTHING;
-- thêm được 0 dòng: đã có người làm rồi, dừng
UPDATE wallet SET balance = balance + 10;
COMMIT;
```

👉 Thừa **0**. Giao 150 lần, cộng đúng 90 lần.

Hai điều làm nên chuyện:

- **Khóa chính** là trọng tài. Hai người cùng `INSERT` thì người sau **đứng chờ** người trước. Người trước COMMIT thì người sau thêm được 0 dòng. Người trước ROLLBACK thì người sau làm tiếp.
- **Cùng transaction** với việc cộng tiền. Chết ở giữa thì cả hai cùng mất, lần giao sau làm lại từ đầu.

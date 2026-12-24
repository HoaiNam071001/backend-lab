Người ghi giơ tay trước khi ghi, người chụp chờ mọi cánh tay hạ xuống:

```sql
-- Mỗi lần ghi bút toán, trước khi INSERT:
SELECT 1 FROM accounts WHERE id = 1 FOR SHARE;    -- nhiều người cùng giữ được

-- Job chụp số dư:
SELECT 1 FROM accounts WHERE id = 1 FOR UPDATE;   -- phải chờ hết mọi FOR SHARE
UPDATE accounts SET (snap_id, snap_balance) = (SELECT max(id), sum(amount) ...);
```

👉 Khớp từng đồng, **5 trang**. Với 1 triệu bút toán vẫn là 5 trang.

Xem nhật ký: job chụp chạy sau khi Lan commit, và số chụp được lớn hơn bản trước đúng 500.000.

Hai chi tiết quan trọng:

- Khóa phải lấy **trước** `INSERT`. Nhờ vậy ai chưa kịp khóa thì chắc chắn sẽ nhận id lớn hơn mốc.
- `FOR UPDATE` là một câu **riêng**. Gộp vào câu tính tổng thì tổng vẫn tính theo ảnh cũ, đúng cái bẫy ở chủ đề 53.

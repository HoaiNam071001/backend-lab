```sql
BEGIN;
SELECT generation FROM active WHERE id = 1 FOR UPDATE;   -- giữ khóa từ lúc kiểm tra
-- ... khựng ở đây thì người khác phải chờ ...
UPDATE active SET generation = $1 WHERE id = 1;
COMMIT;
```

👉 Cuối cùng cũng là **bản 5**. Nhưng worker B mất **512 ms** thay vì 3 ms, vì phải chờ worker A tỉnh dậy.

| Ưu | Nhược |
|---|---|
| Ở giữa làm được logic phức tạp | Một worker khựng là **tất cả** cùng chờ |

Ta có nhiều worker chính là để một cái hỏng không làm dừng cả hệ thống. Cách này đánh mất đúng điều đó.

Nó cũng chỉ dùng được khi nơi ghi là một database có khóa. API DNS, file trên S3, thiết bị mạng thì không có `FOR UPDATE`, còn điều kiện "chỉ ghi nếu mới hơn" thì nhiều nơi hỗ trợ.

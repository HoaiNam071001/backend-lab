```sql
CREATE INDEX ON orders (created_at) WHERE status = 'pending';
```

**Ý tưởng:** chỉ đưa vào index những dòng thỏa điều kiện `WHERE`. Đơn chuyển sang `done` thì tự rời khỏi index.

Lần đo mẫu: index còn **64 KB**, nhỏ hơn gần 100 lần, tốc độ query như cũ. Index này cũng **không lớn lên** theo số đơn cũ, chỉ theo số đơn đang chờ.

| Ưu | Nhược |
|---|---|
| Nhỏ, luôn nằm gọn trong bộ nhớ | Query phải có đúng điều kiện `status = 'pending'` thì mới dùng được |
| Ghi các đơn khác không tốn công sửa index | Mỗi trạng thái cần tìm phải có index riêng |

**Cẩn thận:** nếu code truyền trạng thái qua tham số (`status = $1`), planner có lúc không dám dùng partial index vì không chắc `$1` là `'pending'`. Hãy viết thẳng `'pending'` trong câu SQL.

**Công dụng khác rất hay:** ràng buộc duy nhất có điều kiện. Ví dụ mỗi user chỉ có một gói đang hoạt động:

```sql
CREATE UNIQUE INDEX ON subscriptions (user_id) WHERE status = 'active';
```

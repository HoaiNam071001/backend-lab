```sql
SELECT id FROM posts
WHERE (created_at, id) < ($1, $2)      -- so sánh cả cặp
ORDER BY created_at DESC, id DESC
LIMIT 20;
```

So sánh cả cặp giống xếp từ điển: so `created_at` trước, bằng nhau mới so `id`. Postgres hiểu đây là **một điểm** trong index:

```
->  Index Only Scan using posts_feed on posts (rows=20)
      Index Cond: (ROW(created_at, id) < ROW(...))
      Buffers: shared hit=1 read=3
```

Lần đo mẫu: **4 trang**, ở vị trí 1% hay 90% cũng vậy.

**Cần có index đúng thứ tự sắp xếp:** `CREATE INDEX ON posts (created_at DESC, id DESC)`.

| Ưu | Nhược |
|---|---|
| Tốc độ không đổi theo độ sâu | Không nhảy thẳng tới trang 57 được |
| Không lặp, không sót khi có bài mới (bài sau) | Mỗi kiểu sắp xếp cần index và cursor riêng |

**Trả cursor cho client thế nào:** gói `created_at` và `id` của bài cuối thành một chuỗi, ví dụ base64 của JSON. Client chỉ gửi lại nguyên chuỗi, không cần hiểu bên trong, nên sau này bạn đổi định dạng thoải mái.

```sql
WHERE (created_at, id) < ($1, $2)
ORDER BY created_at DESC, id DESC
LIMIT 20
```

**Ý tưởng:** `id` là duy nhất, nên cặp `(created_at, id)` chỉ đúng **một** bài. Không còn chỗ mơ hồ khi nhiều bài trùng thời gian.

- Bài mới được thêm ở phía trước cursor, không làm xê dịch phần phía sau. Không lặp.
- Bài trùng thời gian được phân biệt bằng `id`. Không sót.

**Giới hạn:** cursor chỉ đúng khi cột sắp xếp **không đổi**. Nếu xếp theo `updated_at` hay theo lượt thích, một bài có thể nhảy từ sau ra trước cursor trong lúc bạn đang lướt.

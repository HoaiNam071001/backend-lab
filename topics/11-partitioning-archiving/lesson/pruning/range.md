```sql
SELECT count(*) FROM logs
WHERE user_id = 42
  AND created_at >= '2025-06-01' AND created_at < '2025-07-01';
```

👉 Mở **1/12 partition**, chạm **4 trang** thay vì 38.

Cột đứng một mình ở một vế, so sánh với hằng số. Postgres đối chiếu thẳng với ranh giới của từng partition và bỏ 11 cái còn lại ngay lúc lập kế hoạch.

Dùng `>=` và `<`, đừng dùng `BETWEEN`: `BETWEEN '2025-06-01' AND '2025-07-01'` lấy cả đúng 0 giờ ngày 1/7, sót sang tháng sau và mở thêm một partition.

Truyền tham số `$1`, `$2` vẫn được bỏ qua đúng partition.

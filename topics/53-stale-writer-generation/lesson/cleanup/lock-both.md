```sql
-- Người trực: khóa trước, bằng một câu RIÊNG
BEGIN;
SELECT 1 FROM active WHERE id = 1 FOR UPDATE;      -- chờ ở đây
UPDATE active SET generation = p.generation        -- câu mới, ảnh chụp mới
FROM plans p WHERE active.id = 1 AND p.generation = 1;
COMMIT;
```

**Ý tưởng:** tách việc chờ khóa ra khỏi việc đọc dữ liệu. Có khóa rồi mới bắt đầu câu `UPDATE`, nên nó thấy đúng là bản 1 không còn.

👉 `UPDATE` sửa **0 dòng**. Người trực biết ngay bản 1 đã bị xóa, hệ thống giữ bản 5, DNS vẫn trả lời.

| Ưu | Nhược |
|---|---|
| Không cần đổi schema | **Mọi** chỗ sửa con trỏ đều phải nhớ khóa trước |
| | Quên một chỗ là lỗi quay lại, không ai báo |

```sql
-- Job dọn dẹp
BEGIN;
SELECT generation FROM active WHERE id = 1 FOR UPDATE;    -- khóa con trỏ
DELETE FROM plans WHERE generation <= 3 AND generation <> $1;
COMMIT;

-- Người trực: chỉ quay về nếu bản đó còn tồn tại
UPDATE active SET generation = p.generation
FROM plans p WHERE active.id = 1 AND p.generation = 1;
```

Trông kín kẽ: job giữ khóa, người trực phải chờ. Và câu `UPDATE` chỉ sửa khi **tìm thấy** bản 1 trong `plans`.

👉 Bấm **Chạy**. **Vẫn hỏng.** Người trực chờ job xong, câu `UPDATE` sửa được 1 dòng, và con trỏ trỏ tới bản 1 đã bị xóa.

```timeline
{
  "title": "Chờ xong vẫn nhìn ảnh chụp cũ",
  "lanes": ["Job dọn dẹp", "Người trực"],
  "mem": {"khóa con trỏ": "trống", "bản 1": "còn"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "khóa con trỏ", "set": {"khóa con trỏ": "job"}},
    {"lane": 1, "kind": "read", "text": "UPDATE bắt đầu: chụp ảnh dữ liệu", "note": "Trong ảnh này, bản 1 vẫn còn."},
    {"lane": 1, "kind": "wait", "text": "… chờ khóa con trỏ"},
    {"lane": 0, "kind": "write", "text": "xóa bản 1, COMMIT", "set": {"khóa con trỏ": "trống", "bản 1": "đã xóa"}},
    {"lane": 1, "kind": "info", "text": "được khóa, xem lại dòng active", "note": "Postgres chỉ đọc lại dòng vừa phải chờ. Dòng của plans vẫn lấy từ ảnh cũ."},
    {"lane": 1, "kind": "fail", "text": "ghi: trỏ tới bản 1"}
  ],
  "end": {"ok": false, "text": "Có khóa mà vẫn sai"}
}
```

Đây là hành vi thật của mức mặc định `READ COMMITTED`: mỗi câu lệnh nhìn dữ liệu tại lúc **câu đó bắt đầu**, kể cả khi sau đó nó phải chờ rất lâu.

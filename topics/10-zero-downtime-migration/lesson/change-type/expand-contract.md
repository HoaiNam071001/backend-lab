Cách này có tên là **expand and contract** (mở rộng rồi thu gọn). Cột cũ và cột mới sống song song một thời gian.

```sql
-- 1. Mở rộng: thêm cột mới, trigger chép mọi lần ghi từ giờ sang cột mới
ALTER TABLE views ADD COLUMN n_new bigint;
CREATE TRIGGER sync_n BEFORE INSERT OR UPDATE ON views ...   -- NEW.n_new := NEW.n

-- 2. Chép dữ liệu cũ, mỗi đợt 5.000 dòng, mỗi đợt một transaction
UPDATE views SET n_new = n WHERE id BETWEEN $1 AND $2 AND n_new IS NULL;

-- 3. Thu gọn: đổi tên trong một transaction rất ngắn
ALTER TABLE views DROP COLUMN n;
ALTER TABLE views RENAME COLUMN n_new TO n;
```

```timeline
{
  "title": "Hai cột sống song song",
  "lanes": ["Migration", "Ứng dụng"],
  "mem": {"cột n": "đang dùng", "cột n_new": "chưa có"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "thêm n_new + trigger", "set": {"cột n_new": "trống"}, "note": "Khóa trong chớp mắt."},
    {"lane": 1, "kind": "write", "text": "UPDATE n = 7", "note": "Trigger tự ghi luôn n_new = 7. Dữ liệu mới từ giờ luôn khớp."},
    {"lane": 0, "kind": "write", "text": "chép 5.000 dòng cũ", "set": {"cột n_new": "1%"}},
    {"lane": 1, "kind": "ok", "text": "đọc, ghi bình thường"},
    {"lane": 0, "kind": "write", "text": "chép tiếp …", "set": {"cột n_new": "100%"}},
    {"lane": 0, "kind": "ok", "text": "bỏ n, đổi tên n_new → n", "set": {"cột n": "bigint", "cột n_new": "không còn"}, "note": "Lại chỉ khóa trong chớp mắt."}
  ],
  "end": {"ok": true, "text": "Ứng dụng không hề dừng"}
}
```

👉 Lần đo mẫu: migration mất 2.285 ms, gấp đôi bản kia. Nhưng ứng dụng khựng nhiều nhất **26 ms**, làm được 9.726 request, và **không mất lần ghi nào**.

**Phải có trigger trước khi chép.** Ngược lại thì những dòng bị sửa trong lúc chép sẽ mang giá trị cũ sang cột mới.

**Lỗi bạn sẽ gặp:** sau khi đổi tên, mỗi connection báo một lần `cached plan must not change result type`, vì câu lệnh đã chuẩn bị sẵn còn nhớ kiểu cũ. Trong bài có khoảng 8 lần, mỗi connection một lần. Ứng dụng cần gọi lại, và lần gọi lại có thể trúng một connection khác cũng chưa cập nhật, nên phải thử hơn một lần.

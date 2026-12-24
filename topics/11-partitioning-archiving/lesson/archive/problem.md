Bảng log ghi liên tục, chính sách chỉ giữ 12 tháng. Mỗi tháng phải xóa một tháng cũ, hàng chục triệu dòng.

```sql
DELETE FROM logs WHERE created_at < '2025-02-01';
```

Nhìn thì đơn giản. Nhưng ở chủ đề 07 ta biết `DELETE` chỉ **đánh dấu** từng dòng là đã chết. Dữ liệu vẫn nằm trên đĩa, index vẫn trỏ vào đó, và VACUUM phải đi dọn sau.

**Partition** là chia một bảng lớn thành nhiều bảng con theo tháng. Ứng dụng vẫn thấy một bảng `logs`, nhưng mỗi tháng là một file riêng.

```timeline
{
  "title": "Xóa tháng 1 bằng hai cách",
  "lanes": ["Một bảng lớn", "Chia theo tháng"],
  "mem": {"đĩa bảng lớn": "120 GB", "đĩa bảng chia": "120 GB"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "đánh dấu từng dòng …", "note": "Mỗi dòng một bản ghi trong WAL. Replica cũng phải làm lại y hệt."},
    {"lane": 1, "kind": "ok", "text": "bỏ file của tháng 1", "set": {"đĩa bảng chia": "110 GB"}},
    {"lane": 0, "kind": "write", "text": "VACUUM dọn index …"},
    {"lane": 0, "kind": "fail", "text": "đĩa không giảm", "note": "Chỗ trống chỉ dùng lại được cho bảng này."}
  ],
  "end": {"ok": true, "text": "Xé một tờ lịch nhanh hơn tẩy từng ngày trên đó"}
}
```

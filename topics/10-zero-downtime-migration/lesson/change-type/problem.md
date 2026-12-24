Cột `int` chứa được tối đa khoảng 2,1 tỷ. Bảng lượt xem sắp tới ngưỡng đó. Vượt qua là mọi lệnh ghi báo `integer out of range`. Phải đổi sang `bigint`.

`int` chiếm 4 byte, `bigint` chiếm 8 byte, nên Postgres phải **viết lại từng dòng** của bảng, và dựng lại mọi index. Trong lúc đó, không ai được đụng vào bảng, kể cả đọc.

```timeline
{
  "title": "ALTER COLUMN TYPE trên bảng lớn",
  "lanes": ["ALTER TABLE", "Mọi người dùng"],
  "mem": {"đã viết lại": "0%", "bảng": "bình thường"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "khóa ACCESS EXCLUSIVE", "set": {"bảng": "cấm đọc, cấm ghi"}},
    {"lane": 1, "kind": "wait", "text": "đọc, ghi … chờ hết"},
    {"lane": 0, "kind": "write", "text": "chép từng dòng …", "set": {"đã viết lại": "50%"}},
    {"lane": 0, "kind": "write", "text": "dựng lại index …", "set": {"đã viết lại": "100%"}},
    {"lane": 0, "kind": "unlock", "text": "xong", "set": {"bảng": "bình thường"}}
  ],
  "end": {"ok": false, "text": "500 triệu dòng: có thể đứng hàng giờ"}
}
```

`lock_timeout` ở bài 1 không cứu được: lấy khóa thì nhanh, **giữ** khóa mới lâu.

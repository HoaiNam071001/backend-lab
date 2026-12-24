Hệ thống ghi nhật ký mọi việc: ai xem gì, ai chuyển bao nhiêu. Rồi một admin tự chuyển 500 triệu cho mình. Admin có toàn quyền trên database, và nhật ký **nằm trong chính database đó**.

```timeline
{
  "title": "Camera do kẻ trộm quản lý",
  "lanes": ["Admin", "Bảng audit", "Kiểm toán viên"],
  "mem": {"dòng 500": "tự chuyển 500 triệu"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "chuyển tiền cho mình"},
    {"lane": 1, "kind": "write", "text": "ghi lại dòng 500"},
    {"lane": 0, "kind": "write", "text": "UPDATE audit ... WHERE id = 500", "set": {"dòng 500": "xem báo cáo"}},
    {"lane": 2, "kind": "read", "text": "đọc nhật ký"},
    {"lane": 2, "kind": "ok", "text": "mọi thứ bình thường"}
  ],
  "end": {"ok": false, "text": "Nhật ký sửa được thì không chứng minh được gì"}
}
```

Không ngăn được người có toàn quyền **sửa**. Nhưng có thể làm cho mọi lần sửa đều **để lại dấu vết**, như sổ có đánh số trang và đóng dấu giáp lai: xé một trang là thấy.

Bài này thử bốn cách phá:

1. Sửa một dòng.
2. Xóa một dòng ở giữa.
3. Xóa mọi dòng từ đó về cuối.
4. Sửa rồi **tính lại** mọi hash cho khớp.

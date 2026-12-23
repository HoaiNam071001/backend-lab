Bài trước nói về tốc độ. Bài này nói về **kết quả sai**, xảy ra ngay cả với bảng rất nhỏ.

Bạn đang đọc trang 1. Trong lúc đó có người đăng bài mới. Bạn bấm sang trang 2.

```timeline
{
  "title": "OFFSET, mỗi trang 3 bài",
  "lanes": ["Người đọc", "Người đăng bài"],
  "mem": {"danh sách": "E D C B A"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "trang 1: OFFSET 0", "note": "Thấy E, D, C."},
    {"lane": 1, "kind": "write", "text": "đăng bài F", "set": {"danh sách": "F E D C B A"}, "note": "Mọi bài bị đẩy lùi một vị trí."},
    {"lane": 0, "kind": "read", "text": "trang 2: OFFSET 3", "note": "Bỏ 3 bài đầu (F, E, D), nên thấy C, B, A. Bài C hiện lần thứ hai!"}
  ],
  "end": {"ok": false, "text": "Bài C bị lặp. Nếu có bài bị xóa thay vì thêm, sẽ có bài bị sót"}
}
```

Người đọc thấy bài lặp thì chỉ hơi khó chịu. Nhưng nếu đó là script đồng bộ đơn hàng sang hệ thống khác, **sót** một dòng là mất dữ liệu.

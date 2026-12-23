Lan mở trang sửa bài viết để sửa **tiêu đề**. Minh cũng mở để sửa **nội dung**. Cả hai ngồi gõ vài phút rồi bấm Lưu.

```timeline
{
  "title": "Lưu cả form, người sau đè người trước",
  "lanes": ["Lan (sửa tiêu đề)", "Minh (sửa nội dung)"],
  "mem": {"tiêu đề": "cũ", "nội dung": "cũ"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "mở form: cũ / cũ"},
    {"lane": 1, "kind": "read", "text": "mở form: cũ / cũ"},
    {"lane": 0, "kind": "write", "text": "lưu: MỚI / cũ", "set": {"tiêu đề": "MỚI"}},
    {"lane": 1, "kind": "write", "text": "lưu: cũ / MỚI", "set": {"tiêu đề": "cũ", "nội dung": "MỚI"}, "note": "Form của Minh vẫn chứa tiêu đề cũ, và nó được gửi lên cùng."}
  ],
  "end": {"ok": false, "text": "Tiêu đề của Lan biến mất. Cả hai đều thấy thông báo Lưu thành công"}
}
```

Khác với bài trừ kho, ở giữa là **con người**. Thời gian giữa đọc và ghi không phải 2 ms mà là vài phút, thậm chí người dùng đóng tab bỏ đi.

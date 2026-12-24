Bạn giữ 1 triệu người dùng trong RAM cho nhanh. Cache nằm yên, không ai thêm bớt. Vậy GC chẳng có gì để làm?

GC của Go không đi tìm **rác**. Nó đi tìm **đồ còn dùng**, đánh dấu từng cái, phần còn lại mới là rác. Đồ còn dùng càng nhiều thì đi càng lâu, kể cả khi chẳng có rác nào.

```timeline
{
  "title": "Kiểm kê kho",
  "lanes": ["GC", "Slice con trỏ", "Slice phẳng"],
  "mem": {"đã ghé thăm": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "bắt đầu từ slice"},
    {"lane": 1, "kind": "read", "text": "con trỏ → user 1 → con trỏ → tên", "set": {"đã ghé thăm": 2}},
    {"lane": 1, "kind": "read", "text": "con trỏ → user 2 → con trỏ → tên", "set": {"đã ghé thăm": 4}},
    {"lane": 1, "kind": "wait", "text": "... 1 triệu user", "set": {"đã ghé thăm": 2000000}, "note": "Mỗi bước là một lần nhảy tới một chỗ khác trong RAM."},
    {"lane": 2, "kind": "ok", "text": "một khối, bên trong không có con trỏ: xong", "set": {"đã ghé thăm": 1}}
  ],
  "end": {"ok": true, "text": "Cùng dữ liệu, khác hẳn công kiểm kê"}
}
```

Kiểm kho 1 triệu món lẻ thì phải đếm từng món. Đóng hết vào một thùng niêm phong thì chỉ đếm **một thùng**.

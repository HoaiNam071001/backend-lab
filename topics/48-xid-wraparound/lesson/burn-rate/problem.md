2,1 tỷ số nghe rất nhiều. Có nhiều thật không? Tùy bạn tiêu nhanh cỡ nào.

Mỗi transaction có ghi tốn **một** số. Ghi 1.000 dòng mỗi giây:

```timeline
{
  "title": "Cùng số dòng, khác số vé",
  "lanes": ["Từng dòng một", "Theo lô 1.000", "Bộ đếm XID"],
  "mem": {"đã tiêu": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "INSERT dòng 1"},
    {"lane": 2, "kind": "info", "text": "phát 1 số", "set": {"đã tiêu": 1}},
    {"lane": 0, "kind": "write", "text": "INSERT dòng 2"},
    {"lane": 2, "kind": "info", "text": "phát 1 số", "set": {"đã tiêu": 2}},
    {"lane": 0, "kind": "info", "text": "... 998 dòng nữa"},
    {"lane": 2, "kind": "info", "text": "1.000 dòng, 1.000 số", "set": {"đã tiêu": 1000}},
    {"lane": 1, "kind": "write", "text": "INSERT 1.000 dòng một lần"},
    {"lane": 2, "kind": "ok", "text": "1.000 dòng, 1 số", "set": {"đã tiêu": 1001}}
  ],
  "end": {"ok": true, "text": "Khác nhau 1.000 lần"}
}
```

Như đi xe buýt: vé tính theo **chuyến**, không theo người. Bài này chở 3.000 người bằng ba cách và đếm số vé.

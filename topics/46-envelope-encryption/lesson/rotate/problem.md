Kho có hàng triệu tài liệu đã mã hóa bằng **một khóa chính**. Quy định bắt đổi khóa mỗi năm. Hoặc tệ hơn: khóa vừa bị lộ và phải đổi **ngay**.

Đổi khóa nghĩa là khóa cũ sẽ bị hủy. Mọi thứ khóa bằng khóa cũ phải được khóa lại bằng khóa mới.

```timeline
{
  "title": "Đổi ổ khóa cho cả kho",
  "lanes": ["Job xoay khóa", "Kho 125 MB", "Khóa chính"],
  "mem": {"đã làm (MB)": 0},
  "steps": [
    {"lane": 2, "kind": "info", "text": "có khóa mới"},
    {"lane": 0, "kind": "read", "text": "đọc tài liệu 1, giải mã, mã hóa lại, ghi"},
    {"lane": 1, "kind": "write", "text": "... 2.000 tài liệu", "set": {"đã làm (MB)": 125}, "note": "Với 100 TB thật thì là nhiều ngày đọc ghi liên tục."},
    {"lane": 2, "kind": "wait", "text": "chưa xong thì chưa hủy được khóa cũ"}
  ],
  "end": {"ok": false, "text": "Khóa đã lộ vẫn phải để đó, tới khi chép xong cả kho"}
}
```

**Envelope encryption** (mã hóa phong bì) sửa chuyện này bằng hai lớp khóa: tài liệu khóa bằng **data key**, còn data key khóa bằng khóa chính. Như khu chung cư: chìa mỗi nhà cất trong một hộp, bảo vệ giữ khóa hộp. Đổi khóa hộp thì không phải thay ổ khóa từng nhà.

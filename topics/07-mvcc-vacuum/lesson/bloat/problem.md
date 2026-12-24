Bảng `accounts` có 10.000 dòng. Ứng dụng chỉ sửa số dư, không thêm dòng nào. Vài tuần sau, file của bảng to gấp 20 lần.

Lý do: trong Postgres, `UPDATE` **không sửa tại chỗ**. Nó ghi một bản mới của dòng, còn bản cũ nằm lại. Cách làm này gọi là **MVCC**: giữ nhiều phiên bản, để người đang đọc vẫn thấy bản cũ mà không phải chờ người ghi.

```timeline
{
  "title": "Ba lần UPDATE một dòng",
  "lanes": ["Ứng dụng", "File của bảng"],
  "mem": {"bản đang dùng": 1, "bản đã chết": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "UPDATE balance = 1"},
    {"lane": 1, "kind": "info", "text": "ghi bản mới, bản cũ thành rác", "set": {"bản đã chết": 1}, "note": "Bản cũ không ai cần nữa gọi là dead tuple."},
    {"lane": 0, "kind": "write", "text": "UPDATE balance = 2"},
    {"lane": 1, "kind": "info", "text": "lại thêm một bản", "set": {"bản đã chết": 2}},
    {"lane": 0, "kind": "write", "text": "UPDATE balance = 3"},
    {"lane": 1, "kind": "fail", "text": "1 dòng thật, 3 bản rác", "set": {"bản đã chết": 3}, "note": "Đọc cả bảng phải đi qua cả rác."}
  ],
  "end": {"ok": false, "text": "Số dòng không đổi, file to gấp 4"}
}
```

**VACUUM** là người dọn rác: đánh dấu chỗ của các bản đã chết là "trống, dùng lại được". Bảng phình vì rác nhiều hơn mức cần thiết gọi là **bloat**.

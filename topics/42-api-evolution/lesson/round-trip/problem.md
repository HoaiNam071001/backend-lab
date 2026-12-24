Bạn học được bài trước: chỉ **thêm** trường, không đổi gì cũ. Hồ sơ người dùng có thêm `emergency_phone`. An toàn tuyệt đối?

App cũ có màn hình sửa hồ sơ: đọc về, sửa một chỗ, gửi **cả hồ sơ** lên.

```timeline
{
  "title": "App cũ xóa thứ nó không biết",
  "lanes": ["App cũ", "Server", "Database"],
  "mem": {"phone": "0900...", "emergency_phone": "0911..."},
  "steps": [
    {"lane": 0, "kind": "read", "text": "GET /users/1"},
    {"lane": 1, "kind": "send", "text": "name, phone, emergency_phone"},
    {"lane": 0, "kind": "info", "text": "chỉ giữ name và phone", "note": "Struct trong app cũ không có chỗ cho trường thứ ba."},
    {"lane": 0, "kind": "send", "text": "PUT: name, phone mới"},
    {"lane": 1, "kind": "write", "text": "thay cả bản ghi"},
    {"lane": 2, "kind": "fail", "text": "emergency_phone rỗng", "set": {"phone": "0999...", "emergency_phone": ""}}
  ],
  "end": {"ok": false, "text": "Đổi số điện thoại, mất luôn số liên lạc khẩn cấp"}
}
```

Như gửi tờ khai cho người chỉ đọc được hai dòng đầu. Họ chép lại thành tờ mới, và các dòng họ không hiểu thì biến mất.

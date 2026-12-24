Kế hoạch cũ tích lại nhiều, nên có một job dọn dẹp: chỉ giữ 2 bản mới nhất. Job cẩn thận **không xóa bản đang dùng**.

Đúng lúc job đang chạy, bản 5 có lỗi và người trực quay về bản 1.

```timeline
{
  "title": "Xóa đúng bản vừa được dùng lại",
  "lanes": ["Job dọn dẹp", "Người trực"],
  "mem": {"đang dùng": "bản 5", "kế hoạch còn lại": "1 2 3 4 5"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "bản đang dùng? → 5"},
    {"lane": 0, "kind": "wait", "text": "khựng …"},
    {"lane": 1, "kind": "write", "text": "quay về bản 1", "set": {"đang dùng": "bản 1"}},
    {"lane": 0, "kind": "write", "text": "xóa 1, 2, 3 (trừ bản 5)", "set": {"kế hoạch còn lại": "4 5"}, "note": "Job vẫn tin bản 5 đang được dùng."},
    {"lane": 1, "kind": "fail", "text": "DNS → rỗng", "note": "Con trỏ trỏ tới bản 1, mà bản 1 không còn."}
  ],
  "end": {"ok": false, "text": "Không còn địa chỉ nào để trả lời"}
}
```

Đây là bước thứ hai của sự cố AWS: kế hoạch cũ được áp lại, rồi job dọn dẹp thấy nó "quá cũ" và xóa. Tên miền của DynamoDB trả về **danh sách rỗng**, và hệ thống tự động không tự gỡ ra được.

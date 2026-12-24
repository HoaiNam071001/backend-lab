Autovacuum chạy đều, cấu hình tốt, vậy mà bảng vẫn phình. Thủ phạm thường là **một transaction mở quá lâu** ở đâu đó.

VACUUM chỉ được xóa bản cũ khi **chắc chắn không ai còn cần nó**. Một báo cáo mở transaction từ 9 giờ sáng có quyền thấy dữ liệu của 9 giờ sáng, nên mọi bản rác sinh ra từ lúc đó đều phải giữ lại.

```timeline
{
  "title": "Một người chưa về, cả rạp chưa được dọn",
  "lanes": ["Báo cáo", "Ứng dụng", "VACUUM"],
  "mem": {"rác": 0, "rác dọn được": 0},
  "steps": [
    {"lane": 0, "kind": "read", "text": "BEGIN, SELECT ...", "note": "Từ giờ báo cáo có quyền thấy dữ liệu đúng tại thời điểm này."},
    {"lane": 1, "kind": "write", "text": "UPDATE cả bảng", "set": {"rác": 5000}},
    {"lane": 2, "kind": "fail", "text": "dọn được 0", "note": "Lỡ báo cáo đọc tiếp thì sao? Không dám xóa."},
    {"lane": 1, "kind": "write", "text": "UPDATE cả bảng", "set": {"rác": 10000}},
    {"lane": 2, "kind": "fail", "text": "dọn được 0"},
    {"lane": 0, "kind": "wait", "text": "đi ăn trưa, quên COMMIT"}
  ],
  "end": {"ok": false, "text": "VACUUM vẫn chạy đều, và vẫn vô dụng"}
}
```

Điều khó chịu: báo cáo có thể đọc **bảng hoàn toàn khác** trong cùng database. Nó vẫn chặn việc dọn ở mọi bảng.

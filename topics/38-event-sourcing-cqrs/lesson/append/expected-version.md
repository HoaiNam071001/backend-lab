Mỗi sự kiện mang số phiên bản, và database đảm bảo mỗi số chỉ có **một** chủ:

```sql
ALTER TABLE events ADD UNIQUE (stream, version);

INSERT INTO events (stream, version, amount) VALUES (1, 6, -100);
-- lỗi 23505 nếu đã có ai ghi phiên bản 6
```

Nói bằng lời: "tôi quyết định dựa trên 5 sự kiện, nên sự kiện của tôi phải là số 6". Ai đó đã chiếm số 6 thì quyết định của mình dựa trên thông tin cũ. Đọc lại, kiểm tra lại, thử lại.

👉 Đúng **5 người** rút được, 5 người bị từ chối, số dư **0**. Tốn 35 lần thử lại.

```timeline
{
  "title": "Tranh nhau số phiên bản",
  "lanes": ["Người A", "Bảng sự kiện", "Người B"],
  "mem": {"phiên bản": 5, "số dư": 100},
  "steps": [
    {"lane": 0, "kind": "read", "text": "phiên bản 5, còn 100"},
    {"lane": 2, "kind": "read", "text": "phiên bản 5, còn 100"},
    {"lane": 0, "kind": "write", "text": "ghi phiên bản 6: rút 100", "set": {"phiên bản": 6, "số dư": 0}},
    {"lane": 2, "kind": "fail", "text": "ghi phiên bản 6: trùng"},
    {"lane": 2, "kind": "retry", "text": "đọc lại: phiên bản 6, còn 0"},
    {"lane": 2, "kind": "ok", "text": "từ chối: không đủ tiền"}
  ],
  "end": {"ok": true, "text": "Quyết định luôn dựa trên sự kiện mới nhất"}
}
```

Đây chính là optimistic locking (chủ đề 13), với `version` nằm ngay trong sự kiện.

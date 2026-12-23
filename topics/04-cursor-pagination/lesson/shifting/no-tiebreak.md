```sql
WHERE created_at < $1          -- chỉ nhớ thời gian của bài cuối
ORDER BY created_at DESC, id DESC
LIMIT 20
```

Hết lặp, nhưng giờ lại **sót**. Vì sao? Có nhiều bài **trùng thời gian**, ví dụ khi import hàng loạt:

```timeline
{
  "title": "Ba bài B, C, D đăng cùng lúc 10:00, mỗi trang 2 bài",
  "lanes": ["Người đọc"],
  "mem": {"danh sách": "E(11:00) D(10:00) C(10:00) B(10:00) A(9:00)", "cursor": "chưa có"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "trang 1: E, D", "set": {"cursor": "10:00"}, "note": "Bài cuối là D, đăng lúc 10:00. Cursor nhớ 10:00."},
    {"lane": 0, "kind": "read", "text": "trang 2: created_at < 10:00", "note": "C và B cũng đăng lúc 10:00, không nhỏ hơn 10:00, nên bị bỏ qua. Nhảy thẳng tới A."}
  ],
  "end": {"ok": false, "text": "C và B không bao giờ hiện ra"}
}
```

Đổi thành `<=` thì lại lặp D. Chỉ dùng thời gian thì không có cách nào đúng.

👉 Bấm **Chạy**. Lần đo mẫu: **14 bài** không bao giờ hiện ra.

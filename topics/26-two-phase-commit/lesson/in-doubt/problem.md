Bài trước 2PC cho kết quả đúng tuyệt đối. Vậy sao ít ai dùng?

Vì từ lúc `PREPARE` tới lúc có lệnh, mỗi bên phải **giữ nguyên khóa**. Đã hứa commit được thì không thể để ai khác sửa dòng đó.

```timeline
{
  "title": "Đứng chờ một người đã chết",
  "lanes": ["Người điều phối", "Database A", "Khách khác"],
  "steps": [
    {"lane": 1, "kind": "lock", "text": "PREPARE xong, giữ khóa tài khoản 1"},
    {"lane": 0, "kind": "fail", "text": "chết"},
    {"lane": 2, "kind": "wait", "text": "nạp tiền vào tài khoản 1", "note": "Khách này không dính gì tới lần chuyển tiền kia."},
    {"lane": 1, "kind": "wait", "text": "không được commit, không được hủy", "note": "Trạng thái này gọi là in-doubt: lơ lửng."},
    {"lane": 0, "kind": "info", "text": "sống lại, đọc nhật ký, ra lệnh"},
    {"lane": 1, "kind": "unlock", "text": "COMMIT PREPARED"},
    {"lane": 2, "kind": "ok", "text": "giờ mới nạp được"}
  ],
  "end": {"ok": false, "text": "Một server chết, mọi database tham gia bị treo theo"}
}
```

Bài này cho người điều phối chết 1 giây, và đo xem một khách **không liên quan** phải chờ bao lâu.

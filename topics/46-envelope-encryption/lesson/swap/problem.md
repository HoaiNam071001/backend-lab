Số dư mỗi người được mã hóa bằng AES-256. Kẻ xấu ghi được vào database, nhưng **không có khóa**. Không đọc được, không tự tạo được bản mã hợp lệ. An toàn?

Họ đâu cần đọc. Họ chỉ cần **chép**.

```timeline
{
  "title": "Tráo phong bì",
  "lanes": ["Kẻ xấu", "Database", "Server (có khóa)"],
  "mem": {"ty-phu": "🔒A", "ke-xau": "🔒B"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "xem bảng: toàn ký tự vô nghĩa"},
    {"lane": 0, "kind": "write", "text": "chép ô của ty-phu sang ô của mình", "set": {"ke-xau": "🔒A"}, "note": "Không cần biết bên trong là gì, chỉ cần đoán người kia giàu hơn."},
    {"lane": 2, "kind": "read", "text": "giải mã số dư của ke-xau"},
    {"lane": 2, "kind": "ok", "text": "chữ ký hợp lệ: 9.000.000.000", "note": "Đúng là hợp lệ. Bản mã này do chính server tạo ra."},
    {"lane": 0, "kind": "fail", "text": "rút tiền"}
  ],
  "end": {"ok": false, "text": "Bản mã thật, đặt sai chỗ"}
}
```

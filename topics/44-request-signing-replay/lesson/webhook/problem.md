Bạn nhận webhook từ cổng thanh toán. Họ ký, bạn kiểm tra. Bí mật đúng, thuật toán đúng, vậy mà chữ ký **không khớp**. Khó chịu hơn: lúc khớp, lúc không.

Nguyên nhân hầu như luôn là: bạn đang ký **một chuỗi khác** với chuỗi họ đã ký.

```timeline
{
  "title": "Cùng dữ liệu, khác từng byte",
  "lanes": ["Cổng thanh toán", "Framework của bạn", "Code kiểm tra"],
  "mem": {"chuỗi byte": "chưa có"},
  "steps": [
    {"lane": 0, "kind": "send", "text": "ký và gửi {\"amount\": 10}", "set": {"chuỗi byte": "có dấu cách"}},
    {"lane": 1, "kind": "read", "text": "tự parse JSON thành object"},
    {"lane": 1, "kind": "info", "text": "bỏ chuỗi gốc", "set": {"chuỗi byte": "mất"}, "note": "Từ đây chỉ còn dữ liệu, không còn cách viết ban đầu."},
    {"lane": 2, "kind": "write", "text": "mã hóa lại: {\"amount\":10}", "set": {"chuỗi byte": "không dấu cách"}},
    {"lane": 2, "kind": "fail", "text": "chữ ký khác → 401"}
  ],
  "end": {"ok": false, "text": "Từ chối oan một thông báo đã thanh toán"}
}
```

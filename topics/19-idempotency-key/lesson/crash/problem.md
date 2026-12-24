Giờ tiền do **cổng thanh toán bên ngoài** trừ. Transaction của bạn không với tới đó: rollback DB không lấy lại được tiền đã trừ. Và không nên giữ transaction mở trong lúc gọi ra ngoài (chủ đề 01).

Vì vậy phải tách thành ba bước, và server có thể chết ở **giữa hai bước bất kỳ**:

```timeline
{
  "title": "Chết đúng chỗ hiểm",
  "lanes": ["Server", "Cổng thanh toán", "Client"],
  "mem": {"key trong DB": "chưa có", "đã trừ": 0},
  "steps": [
    {"lane": 0, "kind": "write", "text": "1. ghi key: đang xử lý", "set": {"key trong DB": "đang xử lý"}},
    {"lane": 1, "kind": "write", "text": "2. trừ 100", "set": {"đã trừ": 100}},
    {"lane": 0, "kind": "fail", "text": "server chết", "note": "Bước 3 (lưu câu trả lời) không bao giờ xảy ra."},
    {"lane": 2, "kind": "retry", "text": "gọi lại, cùng key"},
    {"lane": 0, "kind": "info", "text": "thấy key đang xử lý …", "note": "Ai đang xử lý? Người đó còn sống không? Tiền đã trừ chưa?"}
  ],
  "end": {"ok": false, "text": "Làm lại thì sợ trừ hai lần, không làm thì khách kẹt mãi"}
}
```

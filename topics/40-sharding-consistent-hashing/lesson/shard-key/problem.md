Bảng đơn hàng của một nền tảng bán hàng: 1.000 shop, chia ra 8 shard. Riêng **một shop lớn** chiếm 30% số đơn.

Phải chọn **shard key**: cột quyết định dòng nào nằm ở đâu. Chọn rồi thì gần như không đổi được nữa, vì đổi nghĩa là chuyển lại toàn bộ dữ liệu.

Hai việc làm nhiều nhất:

1. **Ghi** đơn mới, liên tục.
2. **Đọc** "đơn của shop tôi".

```timeline
{
  "title": "Hai mong muốn kéo về hai phía",
  "lanes": ["Ghi đơn mới", "8 shard", "Shop xem đơn"],
  "steps": [
    {"lane": 0, "kind": "write", "text": "muốn rải đều cả 8 shard"},
    {"lane": 1, "kind": "ok", "text": "không shard nào bị quá tải"},
    {"lane": 2, "kind": "read", "text": "đơn của tôi ở đâu?", "note": "Rải đều thì đơn của một shop nằm khắp nơi."},
    {"lane": 1, "kind": "wait", "text": "phải hỏi cả 8 shard rồi gộp lại"},
    {"lane": 2, "kind": "read", "text": "muốn mọi đơn của tôi nằm một chỗ"},
    {"lane": 1, "kind": "fail", "text": "thì shop lớn đè chết một shard"}
  ],
  "end": {"ok": false, "text": "Không có shard key hoàn hảo, chỉ có hợp với cách dùng"}
}
```

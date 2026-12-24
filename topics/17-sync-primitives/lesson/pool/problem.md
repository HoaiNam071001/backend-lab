Mỗi request cần một buffer 64 KB để dựng câu trả lời, dùng xong thì bỏ. 20.000 request là xin và vứt **1,2 GB** bộ nhớ, và bộ dọn rác (GC) phải chạy liên tục để dọn theo.

`sync.Pool` là một cái giỏ đựng đồ dùng lại: cần thì lấy trong giỏ, xong thì trả vào giỏ, giỏ trống mới làm cái mới. Như ly ở quán cà phê, rửa rồi dùng tiếp thay vì mua ly mới cho mỗi khách.

Và như ly ở quán: **quên rửa là có chuyện**.

```timeline
{
  "title": "Quên Reset buffer",
  "lanes": ["Request của An", "Giỏ (sync.Pool)", "Request của Bình"],
  "mem": {"buffer": "rỗng"},
  "steps": [
    {"lane": 0, "kind": "read", "text": "Get()"},
    {"lane": 0, "kind": "write", "text": "ghi dữ liệu của An", "set": {"buffer": "An: 5 triệu"}},
    {"lane": 0, "kind": "send", "text": "Put()", "note": "Trả về giỏ, dữ liệu của An còn nguyên bên trong."},
    {"lane": 1, "kind": "info", "text": "giữ buffer để dùng lại"},
    {"lane": 2, "kind": "read", "text": "Get()"},
    {"lane": 2, "kind": "write", "text": "ghi tiếp dữ liệu của Bình", "set": {"buffer": "An: 5 triệu, Bình: 2 triệu"}},
    {"lane": 2, "kind": "fail", "text": "Bình nhận được số dư của An"}
  ],
  "end": {"ok": false, "text": "Tối ưu bộ nhớ thành lộ dữ liệu khách hàng"}
}
```

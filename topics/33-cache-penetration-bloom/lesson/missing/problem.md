Trang sản phẩm: tìm trong cache, không có thì hỏi database, có thì cất vào cache. Giờ có con bot quét mã **không tồn tại**:

```timeline
{
  "title": "Thứ không có thì không cache được",
  "lanes": ["Bot", "Cache", "Database"],
  "steps": [
    {"lane": 0, "kind": "read", "text": "sản phẩm 8f3a?"},
    {"lane": 1, "kind": "info", "text": "không có"},
    {"lane": 2, "kind": "read", "text": "SELECT: 0 dòng"},
    {"lane": 1, "kind": "info", "text": "không có gì để cất"},
    {"lane": 0, "kind": "read", "text": "sản phẩm 71c0?"},
    {"lane": 2, "kind": "read", "text": "lại SELECT: 0 dòng", "note": "Cache đứng nhìn. Mọi request đi xuyên qua."}
  ],
  "end": {"ok": false, "text": "Cache trúng 0%, database gánh hết"}
}
```

Hiện tượng này gọi là **cache penetration** (xuyên thủng). Không cần kẻ xấu: link cũ bị xóa mà Google vẫn còn lưu cũng gây ra nó.

Bài này có 100.000 sản phẩm thật, và bot hỏi 50.000 mã ngẫu nhiên không có thật.

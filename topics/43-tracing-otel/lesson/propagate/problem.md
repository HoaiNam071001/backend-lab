Trang thanh toán chậm. Nó đi qua bốn dịch vụ, bốn nhóm khác nhau quản lý. Ai cũng mở biểu đồ của mình lên và nói "bên tôi bình thường".

```timeline
{
  "title": "Một request, bốn mảnh",
  "lanes": ["Đơn hàng", "Thanh toán", "Chống gian lận", "Ngân hàng"],
  "steps": [
    {"lane": 0, "kind": "info", "text": "tôi mất 269 ms, vì chờ thanh toán"},
    {"lane": 1, "kind": "info", "text": "tôi mất 245 ms, vì chờ người khác"},
    {"lane": 2, "kind": "info", "text": "tôi mất 200 ms"},
    {"lane": 3, "kind": "info", "text": "tôi mất 20 ms"}
  ],
  "end": {"ok": false, "text": "Bốn bản ghi rời nhau, giữa hàng triệu bản ghi khác"}
}
```

Hai từ cần biết: **span** là một đoạn việc (ai làm, từ lúc nào tới lúc nào). **Trace** là mọi span của cùng một request, nối lại thành cây.

Bài này chạy **bốn server HTTP thật** trên máy bạn, gọi nhau qua mạng nội bộ.

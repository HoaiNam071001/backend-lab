Bloom filter nhỏ và nhanh, nên dễ tưởng là cắm vào là xong. Có hai cách làm hỏng nó.

**Cho quá ít bit.** Dãy bit đầy dần, mã nào hỏi vào cũng thấy toàn bit bật.

**Quên cập nhật.** Cách này nguy hiểm hơn nhiều:

```timeline
{
  "title": "Sản phẩm có thật mà khách thấy 404",
  "lanes": ["Người bán", "Database", "Bloom filter", "Khách"],
  "steps": [
    {"lane": 0, "kind": "write", "text": "đăng sản phẩm mới"},
    {"lane": 1, "kind": "ok", "text": "đã lưu"},
    {"lane": 2, "kind": "info", "text": "không ai báo cho nó biết"},
    {"lane": 3, "kind": "read", "text": "mở sản phẩm mới"},
    {"lane": 2, "kind": "fail", "text": "\"chắc chắn không có\"", "note": "Database có đấy, nhưng không ai hỏi tới."}
  ],
  "end": {"ok": false, "text": "404 cho một sản phẩm đang bán"}
}
```

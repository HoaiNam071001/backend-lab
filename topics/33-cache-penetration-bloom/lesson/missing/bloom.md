**Bloom filter** là một dãy bit rất nhỏ, trả lời được một câu: "mã này **chắc chắn không có**, hay **có thể có**?"

Cách nó hoạt động: mỗi sản phẩm được băm ra 7 vị trí, và bật 7 bit đó lên. Khi hỏi, xem 7 bit của mã đó:

- Có một bit **tắt**: chắc chắn chưa từng thêm vào. Trả 404 luôn.
- Cả 7 bit **bật**: có thể có, hoặc tình cờ trùng với các mã khác. Đi hỏi database.

```go
if !bloom.MayContain(id) {
    return ErrNotFound      // không đụng tới cache lẫn database
}
```

👉 Chỉ **397** câu query, tức 0,8%. Cả bộ lọc cho 100.000 sản phẩm nặng **122 KB**.

Thử 1 triệu sản phẩm: vẫn **409** câu.

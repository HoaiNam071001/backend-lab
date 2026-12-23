```go
tx.QueryRow(ctx, "SELECT stock FROM products WHERE id = $1 FOR UPDATE", id).Scan(&stock)
if stock <= 0 { return ErrSoldOut }
tx.Exec(ctx, "UPDATE products SET stock = $2 WHERE id = $1", id, stock-1)
tx.Commit(ctx)      // nhả khóa
```

```timeline
{
  "title": "Bi quan: khóa ngay lúc đọc",
  "lanes": ["Khách A", "Khách B"],
  "mem": {"tồn kho": 1, "khóa": "trống"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "SELECT FOR UPDATE → 1", "set": {"khóa": "A giữ"}},
    {"lane": 1, "kind": "wait", "text": "SELECT FOR UPDATE … chờ", "note": "B dừng ngay ở bước đọc."},
    {"lane": 0, "kind": "write", "text": "ghi 0, COMMIT", "set": {"tồn kho": 0, "khóa": "trống"}},
    {"lane": 1, "kind": "read", "text": "được khóa, đọc → 0", "note": "B thấy giá trị mới nhất."},
    {"lane": 1, "kind": "fail", "text": "báo hết hàng"}
  ],
  "end": {"ok": true, "text": "Đúng. B phải chờ A làm xong"}
}
```

| Ưu | Nhược |
|---|---|
| Không bao giờ phải làm lại | Người khác phải chờ, kể cả khi cuối cùng không đụng nhau |
| Code dễ hiểu | Giữ connection trong lúc chờ, dễ cạn pool (chủ đề 01) |
| | Khóa nhiều dòng thì có thể deadlock (chủ đề 06) |

**Dùng khi:** hay đụng nhau, và phần xử lý ở giữa ngắn.

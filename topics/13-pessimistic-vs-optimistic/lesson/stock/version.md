```go
for {
    pool.QueryRow(ctx, "SELECT stock, version FROM products WHERE id = $1", id).Scan(&stock, &version)
    // ... tính toán, không giữ khóa nào ...
    tag, _ := pool.Exec(ctx, `
        UPDATE products SET stock = $2, version = version + 1
        WHERE id = $1 AND version = $3`, id, stock-1, version)
    if tag.RowsAffected() == 1 {
        return nil          // không ai chen vào
    }
    // 0 dòng: có người ghi trước, đọc lại từ đầu
}
```

```timeline
{
  "title": "Lạc quan: lúc ghi mới kiểm tra",
  "lanes": ["Khách A", "Khách B"],
  "mem": {"tồn kho": 5, "version": 7},
  "steps": [
    {"lane": 0, "kind": "read", "text": "đọc 5, version 7"},
    {"lane": 1, "kind": "read", "text": "đọc 5, version 7", "note": "Không ai phải chờ."},
    {"lane": 0, "kind": "write", "text": "ghi 4 nếu version = 7", "set": {"tồn kho": 4, "version": 8}, "note": "Khớp, ghi được."},
    {"lane": 1, "kind": "fail", "text": "ghi 4 nếu version = 7", "note": "Version đã là 8: 0 dòng được sửa. B biết mình dùng số cũ."},
    {"lane": 1, "kind": "retry", "text": "đọc lại 4, version 8"},
    {"lane": 1, "kind": "write", "text": "ghi 3 nếu version = 8", "set": {"tồn kho": 3, "version": 9}}
  ],
  "end": {"ok": true, "text": "Đúng. B phải làm lại một lần"}
}
```

Đây chính là **CAS** của chủ đề 12, nhưng làm bằng SQL.

👉 Bấm **Chạy**. Khi 20 người tranh một sản phẩm: **khoảng 5.700 lần làm lại** cho 400 đơn.

| Ưu | Nhược |
|---|---|
| Không giữ khóa, không giữ connection trong lúc tính | Tranh nhau nhiều thì làm lại rất nhiều, tốn CPU của DB |
| Không deadlock | Phải viết vòng lặp, và nên giới hạn số lần |

**Lỗi hay gặp nhất:** quên kiểm tra `RowsAffected()`. Câu `UPDATE` không khớp dòng nào **không báo lỗi**, và bạn tưởng đã ghi xong.

**Dùng khi:** hiếm khi đụng nhau, hoặc phần xử lý ở giữa lâu.

```go
for _, step := range steps { ... }                                   // song song, không ai chờ ai
tx.Exec(ctx, "UPDATE shops SET orders = orders + 1 WHERE id = 1")   // khóa ở phút chót
tx.Commit(ctx)
```

```timeline
{
  "title": "Khóa dòng nóng ở phút chót",
  "lanes": ["Khách A", "Khách B"],
  "mem": {"khóa dòng shop": "trống"},
  "steps": [
    {"lane": 0, "kind": "write", "text": "bước 1, 2, 3"},
    {"lane": 1, "kind": "write", "text": "bước 1, 2, 3", "note": "Chạy cùng lúc với A."},
    {"lane": 0, "kind": "lock", "text": "UPDATE shops", "set": {"khóa dòng shop": "A"}},
    {"lane": 0, "kind": "unlock", "text": "COMMIT", "set": {"khóa dòng shop": "trống"}},
    {"lane": 1, "kind": "lock", "text": "UPDATE shops", "set": {"khóa dòng shop": "B"}},
    {"lane": 1, "kind": "unlock", "text": "COMMIT", "set": {"khóa dòng shop": "trống"}}
  ],
  "end": {"ok": true, "text": "Chỉ xếp hàng ở đoạn rất ngắn cuối cùng"}
}
```

👉 Lần đo mẫu: **106 ms**, nhanh hơn 17 lần. Không thêm bảng, không thêm cache, chỉ dời một dòng code.

**Cẩn thận hai điều:**

- Nếu khóa **nhiều** dòng, vẫn phải giữ thứ tự cố định giữa chúng để tránh deadlock (chủ đề 06). Khi hai quy tắc mâu thuẫn thì ưu tiên tránh deadlock.
- Nếu bước cuối có thể thất bại (hết hàng), các bước trước phải bỏ đi. Hay thất bại thì nên kiểm tra nhanh, không khóa, ở đầu, rồi khóa và kiểm tra lại ở cuối.

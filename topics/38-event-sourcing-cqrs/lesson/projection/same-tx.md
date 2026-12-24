Vị trí và bảng đọc nằm **cùng một database**. Vậy cho vào cùng transaction:

```go
pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
    updateBalance(tx, e)
    savePosition(tx, e.ID)
    return nil
})
```

👉 Vẫn chết **23 lần**, lệch **0**.

```timeline
{
  "title": "Hoặc cả hai, hoặc không gì cả",
  "lanes": ["Projector", "Database"],
  "mem": {"bảng hiện": 50, "vị trí": 5},
  "steps": [
    {"lane": 0, "kind": "info", "text": "BEGIN"},
    {"lane": 0, "kind": "write", "text": "cộng 10 cho sự kiện 6"},
    {"lane": 0, "kind": "fail", "text": "chết"},
    {"lane": 1, "kind": "info", "text": "tự ROLLBACK", "note": "Bảng vẫn 50, vị trí vẫn 5."},
    {"lane": 0, "kind": "retry", "text": "bật lại, đọc sự kiện 6"},
    {"lane": 1, "kind": "ok", "text": "COMMIT", "set": {"bảng hiện": 60, "vị trí": 6}}
  ],
  "end": {"ok": true, "text": "Sự kiện 6 được tính đúng một lần"}
}
```

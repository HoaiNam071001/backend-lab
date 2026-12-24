```go
pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
    tag, _ := tx.Exec(ctx, `INSERT INTO idempotency_keys (key, body_hash)
                            VALUES ($1, $2) ON CONFLICT (key) DO NOTHING`, key, hash)
    if tag.RowsAffected() == 0 {
        return tx.QueryRow(ctx, "SELECT response ... WHERE key = $1", key).Scan(&resp)
    }
    resp = charge(ctx, tx, amount)                                    // cùng transaction
    tx.Exec(ctx, "UPDATE idempotency_keys SET response = $2 ...", key, resp)
    return nil
})
```

**Ý tưởng:** đảo thứ tự. **Giữ chỗ trước, làm sau.** Khóa chính của bảng đảm bảo chỉ một request giữ được chỗ.

```timeline
{
  "title": "Giữ chỗ trước",
  "lanes": ["Request 1", "Request 2"],
  "mem": {"key": "chưa có", "đã trừ": 0},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "INSERT key → được", "set": {"key": "của request 1"}},
    {"lane": 1, "kind": "wait", "text": "INSERT key … chờ", "note": "Postgres thấy một transaction khác đang ghi cùng key, nên bắt chờ xem nó commit hay rollback."},
    {"lane": 0, "kind": "write", "text": "trừ tiền, lưu câu trả lời", "set": {"đã trừ": 1}},
    {"lane": 0, "kind": "ok", "text": "COMMIT", "set": {"key": "đã xong"}},
    {"lane": 1, "kind": "read", "text": "0 dòng → đọc câu trả lời cũ"}
  ],
  "end": {"ok": true, "text": "Trừ một lần, cả hai nhận cùng mã giao dịch"}
}
```

👉 5 request, trừ **1 lần**, cả 5 nhận đúng cùng một câu trả lời.

Điểm mấu chốt: key, tiền và câu trả lời nằm **chung một transaction**. Lỗi giữa chừng thì tất cả cùng rollback, key biến mất, client gọi lại được.

**Giới hạn:** cách này chỉ đúng khi việc cần làm nằm trong **cùng database**. Gọi cổng thanh toán bên ngoài thì phải làm khác, đó là bài 3.

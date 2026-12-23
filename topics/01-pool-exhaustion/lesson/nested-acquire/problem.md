Lần này không có API chậm nào, nhưng service vẫn **treo cứng**. Lỗi nằm ở chỗ một request cần **hai** connection cùng lúc.

```go
func CreateOrder(ctx context.Context) error {
    tx, _ := pool.Begin(ctx)      // connection thứ nhất
    ...
    price := priceRepo.Load(ctx)  // bên trong dùng pool.QueryRow: connection thứ hai!
    ...
    return tx.Commit(ctx)
}
```

Nhìn `CreateOrder` thì không thấy lỗi, vì connection thứ hai được mượn ở một file khác.

```timeline
{
  "title": "Pool 2 connection, hai request, mỗi request cần 2",
  "lanes": ["Request 1", "Request 2"],
  "mem": {"connection rảnh": 2},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "Begin: mượn conn #1", "set": {"connection rảnh": 1}},
    {"lane": 1, "kind": "lock", "text": "Begin: mượn conn #2", "set": {"connection rảnh": 0}},
    {"lane": 0, "kind": "wait", "text": "Load: cần thêm conn … chờ", "note": "Request 1 chờ ai đó trả connection."},
    {"lane": 1, "kind": "wait", "text": "Load: cần thêm conn … chờ", "note": "Request 2 cũng chờ. Người duy nhất có thể trả là request 1, mà request 1 đang chờ."}
  ],
  "end": {"ok": false, "text": "Cả hai chờ nhau mãi mãi. Postgres không biết gì, vì không có câu SQL nào đang chạy"}
}
```

Đây là **deadlock ở tầng pool**. Khác với deadlock trong Postgres (chủ đề 06), không ai phát hiện và gỡ giúp bạn.

**Vì sao khó bắt:** test một request thì luôn chạy đúng. Lỗi chỉ xảy ra khi số request cùng lúc bằng hoặc hơn số connection.

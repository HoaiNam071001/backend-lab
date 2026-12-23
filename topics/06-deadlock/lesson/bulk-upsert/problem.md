Bài trước dễ thấy vì chỉ có hai dòng. Bài này là deadlock **ẩn**, không ai cố ý khóa gì cả.

Service đếm lượt xem trang. Để đỡ tốn, mỗi worker gom lượt xem trong một `map`, rồi định kỳ ghi cả loạt xuống DB:

```go
for page, n := range counts {     // duyệt map
    tx.Exec(ctx, "INSERT ... ON CONFLICT (page) DO UPDATE SET n = views.n + $2", page, n)
}
```

Go **cố ý** duyệt map theo thứ tự ngẫu nhiên. Mỗi worker upsert cùng các trang nhưng theo thứ tự khác nhau, và mỗi `UPDATE` giữ khóa tới hết transaction.

```timeline
{
  "title": "Hai worker ghi cùng hai trang, khác thứ tự",
  "lanes": ["Worker 1", "Worker 2"],
  "mem": {"khóa /home": "trống", "khóa /about": "trống"},
  "steps": [
    {"lane": 0, "kind": "lock", "text": "upsert /home", "set": {"khóa /home": "W1"}},
    {"lane": 1, "kind": "lock", "text": "upsert /about", "set": {"khóa /about": "W2"}},
    {"lane": 0, "kind": "wait", "text": "upsert /about … chờ"},
    {"lane": 1, "kind": "wait", "text": "upsert /home … chờ", "note": "Lại là vòng tròn, giống hệt bài chuyển tiền."}
  ],
  "end": {"ok": false, "text": "Một worker mất cả batch: 100 lượt xem biến mất"}
}
```

**Vì sao khó tìm:** code không có chữ `LOCK` nào, chỉ có một câu `INSERT`. Lỗi lúc có lúc không, vì phụ thuộc thứ tự ngẫu nhiên.

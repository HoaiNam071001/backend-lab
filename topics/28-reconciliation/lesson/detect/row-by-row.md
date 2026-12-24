Kéo giao dịch của cả hai bên về rồi so theo mã:

```go
for id, a := range ours {
    b, ok := theirs[id]
    switch {
    case !ok:    chiMinhCo++
    case a != b: lechTien++
    }
}
// rồi duyệt theirs để tìm những mã chỉ bên kia có
```

👉 Đủ **12 trên 12**, phân đúng loại. Phải kéo về **199.992 dòng**.

Nếu hai bảng nằm chung một database thì một câu SQL là xong:

```sql
SELECT id, o.amount, t.amount
FROM ours o FULL OUTER JOIN theirs t USING (id)
WHERE o.amount IS DISTINCT FROM t.amount;
```

`FULL OUTER JOIN` giữ cả dòng chỉ có ở một bên. `IS DISTINCT FROM` coi "thiếu" cũng là khác. Dùng `JOIN` thường và `<>` thì mất hẳn hai loại đầu.

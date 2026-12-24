```go
for {
    tag, _ := pool.Exec(ctx, `
        DELETE FROM logs WHERE ctid = ANY(ARRAY(
            SELECT ctid FROM logs WHERE created_at < $1 LIMIT 5000))`, cutoff)
    if tag.RowsAffected() == 0 { break }
}
```

**Ý tưởng:** nhiều transaction ngắn thay vì một transaction dài. (`ctid` là địa chỉ vật lý của dòng, dùng để xóa nhanh theo đợt vì `DELETE` không có `LIMIT`.)

👉 Với 3 triệu dòng: câu lệnh lâu nhất chỉ còn **16 ms** thay vì 697 ms.

| Được | Chưa được |
|---|---|
| Không giữ khóa và snapshot lâu | WAL vẫn 51 MB |
| Dừng giữa chừng không mất công đã làm | Đĩa vẫn không trả lại |
| | VACUUM vẫn phải dọn |

Đây là cách tốt nhất khi bảng **chưa** chia partition, hoặc khi điều kiện xóa không theo thời gian (ví dụ xóa dữ liệu của một khách). Trong bài nó bị tính là chưa đạt vì tiêu chí là trả lại đĩa.

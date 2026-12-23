```go
tx.QueryRow(ctx, "SELECT id ... FOR UPDATE SKIP LOCKED").Scan(&id)
run(id)                                          // transaction vẫn mở
tx.Exec(ctx, "UPDATE jobs SET status = 'done' WHERE id = $1", id)
tx.Commit(ctx)
```

**Ý tưởng:** để Postgres canh giúp. Tiến trình chết thì kết nối đứt, Postgres hoàn tác transaction và nhả khóa. Job chưa bao giờ rời trạng thái `pending`, nên worker khác lấy được ngay.

Lần đo mẫu: cả 4 job được làm lại, xong sau 366 ms.

| Ưu | Nhược |
|---|---|
| Không cần thêm cột hay job dọn dẹp | Giữ connection và transaction suốt lúc chạy |
| Thu hồi gần như ngay lập tức | Nếu **mất mạng** thay vì chết hẳn, Postgres có thể mất rất lâu mới biết. Nên đặt `tcp_keepalives_idle` |

**Dùng khi:** job ngắn.

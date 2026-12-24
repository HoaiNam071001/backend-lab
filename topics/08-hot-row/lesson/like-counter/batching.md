```go
// sau khi like đã commit
pending.Add(1)

// một goroutine nền, mỗi 50 ms
n := pending.Swap(0)
pool.Exec(ctx, "UPDATE counters SET n = n + $1 WHERE post_id = 1", n)
```

**Ý tưởng:** gom nhiều lần cộng 1 thành một lần cộng N.

👉 Lần đo mẫu: 300 like chỉ cần **3 câu UPDATE**, xong trong **106 ms**, nhanh nhất trong ba cách.

| Ưu | Nhược |
|---|---|
| Gần như xóa hẳn tranh chấp | Số hiển thị trễ khoảng 50 ms |
| DB nhẹ hơn nhiều | Server chết đột ngột thì mất phần chưa ghi |

Mất phần chưa ghi có sao không? Ở đây thì không, vì bảng `likes` vẫn đủ từng lượt. Định kỳ đếm lại từ đó là bộ đếm tự đúng. **Quy tắc:** chỉ gom trong RAM thứ gì **tính lại được**. Đừng làm vậy với tiền.

Nhớ ghi nốt phần còn lại khi server tắt êm, nếu không mỗi lần deploy lại mất một ít.

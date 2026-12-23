```go
pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
    ...
    return loadPrice(ctx, pool)   // truyền pool: mượn thêm một connection
})
```

**Vì sao treo:** 5 request đầu mượn hết 5 connection, rồi cả 5 cùng cần thêm một cái nữa. Không ai chịu trả trước.

👉 Bấm **Chạy** rồi mở nhật ký. Lần đo mẫu: **10/10 request thất bại** sau đúng 1 giây (timeout). Dòng "Giữa chừng" cho thấy cả 5 connection bị giữ mà không ai chạy query.

Thử đổi **Số request** thành 4 (ít hơn pool): lỗi biến mất. Đó là lý do test ở máy mình không thấy.

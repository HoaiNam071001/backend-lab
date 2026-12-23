```go
ids := []int{1, 2, 3, ...}        // gom ID của mọi đơn trên trang
rows, _ := pool.Query(ctx,
    "SELECT order_id, name FROM items WHERE order_id = ANY($1)", ids)

for rows.Next() {
    // dùng map để đưa sản phẩm về đúng đơn
    byID[orderID].Items = append(byID[orderID].Items, name)
}
```

**Ý tưởng:** cầm cả danh sách đi chợ một chuyến. Luôn là **2 query**, dù có bao nhiêu đơn. Lần đo mẫu khoảng 3 ms.

| Ưu | Nhược |
|---|---|
| Không lặp dữ liệu đơn hàng | Phải tự ghép trong code |
| Thêm bảng con khác thì chỉ thêm 1 query | Danh sách ID quá dài (hàng chục nghìn) thì nên chia nhỏ |

`= ANY($1)` với một mảng tốt hơn ghép chuỗi `IN ($1, $2, ...)`: câu SQL không đổi theo số phần tử, nên Postgres dùng lại được kế hoạch đã chuẩn bị.

Hàm `Preload` của GORM làm đúng cách này.

**Đây là lựa chọn mặc định tốt.**

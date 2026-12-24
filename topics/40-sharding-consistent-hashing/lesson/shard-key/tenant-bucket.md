```go
home := hash(order.ShopID) % 8
if isBig(order.ShopID) {
    home = (home + hash(order.ID)%4) % 8     // riêng shop lớn: rải ra 4 shard
}
```

👉 Shard nóng nhất nhận **16,8%** (1,3 lần trung bình), và trung bình mỗi lần đọc hỏi **1,9 shard**.

999 shop nhỏ vẫn nằm gọn một chỗ. Chỉ shop lớn trả giá hỏi 4 shard, và họ là khách duy nhất cần thế.

Thử đổi **Chia khách lớn thành mấy phần**:

| Phần | Shard nóng nhất | Shard mỗi lần đọc |
|---|---|---|
| 1 | 3,1 lần | 1 |
| 2 | 1,9 lần | 1,3 |
| 4 | 1,3 lần | 1,9 |
| 8 | 1,0 lần | 3,1 |

Đây là cái núm chỉnh giữa hai mong muốn ở bước đầu.

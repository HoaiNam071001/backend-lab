```go
shard := hash(order.ShopID) % 8
```

👉 Đọc thì lý tưởng: **1 shard**. Join và transaction trong một shop cũng chạy bình thường. Nhưng shard có shop lớn nhận **38,8%** lượt ghi, gấp 3,1 lần trung bình.

Với đa số hệ thống B2B, đây vẫn là **lựa chọn đúng để bắt đầu**. Vấn đề chỉ xuất hiện khi có khách to bất thường, và cách sửa ở bước cuối xây ngay trên nó.

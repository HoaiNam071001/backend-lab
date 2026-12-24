```go
shard := hash(order.CreatedAt.Format("2006-01-02")) % 8
```

👉 **100%** lượt ghi vào **một** shard. Đơn đang tạo lúc nào cũng là đơn của hôm nay, nên hôm nay shard 4 làm hết, ngày mai tới lượt shard khác. Mua 8 máy, dùng được một.

Lỗi này cũng xảy ra khi chia theo **khoảng** của id tự tăng. Mọi thứ tăng dần theo thời gian đều là shard key tệ cho việc ghi.

Đừng nhầm với chủ đề 11: **partition** theo ngày trong **một** database thì rất tốt. Khác nhau ở chỗ các partition đó dùng chung một máy, nên không có chuyện máy này chết còn máy kia ngồi chơi.

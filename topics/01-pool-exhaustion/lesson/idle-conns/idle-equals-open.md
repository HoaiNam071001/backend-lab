```go
db.SetMaxOpenConns(10)
db.SetMaxIdleConns(10)                   // bằng MaxOpenConns
db.SetConnMaxIdleTime(5 * time.Minute)   // rảnh lâu thì đóng bớt
db.SetConnMaxLifetime(30 * time.Minute)  // thay mới định kỳ
```

**Ý tưởng:** đã mở thì giữ lại dùng tiếp. Lần đo mẫu: đúng 10 connection cho cả 20 đợt, mỗi đợt nhanh hơn khoảng 11 lần.

Hai dòng cuối giải quyết phần còn lại:

- **ConnMaxIdleTime** trả bớt connection khi hết giờ cao điểm.
- **ConnMaxLifetime** buộc mở lại định kỳ, để app chuyển sang máy DB mới sau khi failover hoặc đổi DNS. Đừng đặt quá ngắn, nếu không lại quay về lỗi mở liên tục.

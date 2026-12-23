```go
cron.At("08:00", sendDailyReport)   // chạy trên mọi instance
```

👉 Bấm **Chạy**: 3 instance, 3 lần gửi.

Cách chữa tạm hay gặp là đặt biến môi trường `ENABLE_CRON=true` cho riêng một instance. Dùng được, nhưng instance đó chết thì hôm đó không có báo cáo, và rất dễ bật nhầm hai nơi.

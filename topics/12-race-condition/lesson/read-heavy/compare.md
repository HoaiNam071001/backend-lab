Chạy hai lần với hai bộ tham số để thấy điều bất ngờ:

1. **Mặc định** (mỗi lần đọc 1 khóa): Mutex và RWMutex gần bằng nhau, atomic.Pointer bỏ xa cả hai.
2. **"Số khóa đọc trong mỗi lần giữ khóa" = 50** và **"Số lần đọc" = 20.000**: RWMutex bắt đầu thắng Mutex rõ rệt.

Đo trên M1 Pro, 8 goroutine:

| Đoạn đọc | Mutex | RWMutex | atomic.Pointer |
|---|---|---|---|
| 1 key | ~1.100 ns | ~1.000 ns | ~20 ns |
| 50 key | ~4.900 ns | ~1.300 ns | ~740 ns |

Bài học: **đừng đoán, hãy đo.** "Đọc nhiều thì dùng RWMutex" chỉ đúng khi đoạn đọc đủ dài.

1 triệu lượt:

| Cách | Lượt sai | Thời gian |
|---|---|---|
| Biến thường | 17.000 đến 110.000 | 37 ms |
| Atomic | 0 | 39 ms |
| Mutex | 0 | 92 ms |

Bỏ đồng bộ đi chỉ nhanh hơn 2 ms trên 1 triệu lượt. Gần như **không bao giờ** đáng.

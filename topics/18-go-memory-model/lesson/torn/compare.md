4 goroutine đọc, chạy 300 ms:

| Cách | Đọc rách | Lần đọc |
|---|---|---|
| Struct chung | khoảng 535.000 | 66 triệu |
| RWMutex | 0 | 2 triệu |
| atomic.Pointer | 0 | 43 triệu |

Đừng vội kết luận mutex chậm. 2 triệu lần đọc trong 300 ms là gần **7 triệu lần mỗi giây**. Service của bạn hiếm khi cần hơn thế.

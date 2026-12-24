| Cách | Query cùng lúc | Tổng query | Chờ lâu nhất |
|---|---|---|---|
| Không làm gì | 300 | 1.800 | 300 ms |
| Singleflight (5 server) | 5 | 35 | 300 ms |
| Khóa chung | 1 | 7 | 300 ms |
| Trả bản cũ | 1 | 7 | 0 ms |

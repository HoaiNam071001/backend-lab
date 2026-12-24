50 server, 2.000 request/giây vào một kênh:

| Cách | Query cho kênh nóng | p99 kênh khác |
|---|---|---|
| Rải ngẫu nhiên | 633 | 115 ms |
| Cùng kênh về cùng server | 72 | 21 ms |

Tỉ lệ thành công là 100% ở cả hai dòng. Chỉ theo dõi lỗi thì không thấy vấn đề, phải nhìn **độ trễ**.

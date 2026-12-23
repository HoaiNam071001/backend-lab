Bấm **Chạy tất cả**. Lần đo mẫu, 100 đơn, độ trễ mạng 1 ms:

| Cách | Query | Lượt đi về | Thời gian |
|---|---|---|---|
| Vòng lặp | 101 | 101 | 155 ms |
| ANY | 2 | 2 | 3,2 ms |
| JOIN | 1 | 1 | 1,4 ms |
| Batch | 101 | 2 | 4 ms |

Hãy đặt **Độ trễ mạng** = 0 rồi chạy lại. Vòng lặp nhanh hẳn lên và khoảng cách thu nhỏ lại. Đó chính là lý do bạn không thấy lỗi này ở máy mình.

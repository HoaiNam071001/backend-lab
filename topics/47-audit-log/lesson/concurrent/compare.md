16 request cùng lúc, 200 việc:

| Cách | Rẽ nhánh | Việc/giây | Transaction dài 20 ms |
|---|---|---|---|
| Đọc dòng cuối rồi ghi | khoảng 150 | 1.972 | |
| Khóa | 0 | 124 | 34 |
| Nối sau | 0 | 2.149 | 685 |

Cách 3 đánh đổi một khoảng trễ nhỏ: trong chừng 20 ms, việc đã ghi nhưng chưa được đóng dấu.

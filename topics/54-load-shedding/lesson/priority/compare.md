1.000 request mỗi giây, xử lý được khoảng 500, 20% là thanh toán:

| Cách | Thanh toán | Thống kê | Tổng đã làm | Thanh toán p99 |
|---|---|---|---|---|
| Không phân biệt | 52% | 52% | 1.040 | 144 ms |
| Ngưỡng theo loại | 100% | 38% | 1.013 | 94 ms |
| Hai hàng | 100% | 38% | 1.014 | 31 ms |

Cột **Tổng đã làm** gần như bằng nhau. Server không mạnh hơn, chỉ là làm đúng việc hơn.

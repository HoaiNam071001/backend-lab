Xóa một tháng trong bảng 3 triệu dòng:

| Cách | Tổng thời gian | Câu lâu nhất | VACUUM sau đó | WAL | Đĩa trả lại |
|---|---|---|---|---|---|
| Một câu DELETE | 697 ms | 697 ms | 282 ms | 51 MB | 0 |
| DELETE từng đợt | 409 ms | 16 ms | 343 ms | 51 MB | 0 |
| Tách rồi DROP | 33 ms | 19 ms | 0 | 0,1 MB | 47,5 MB |

Với 600.000 dòng (mặc định), `DELETE` và `DROP` mất **thời gian ngang nhau**, khoảng 24 ms. Bảng nhỏ thì chưa cần partition. Lợi ích lớn dần theo cỡ dữ liệu.

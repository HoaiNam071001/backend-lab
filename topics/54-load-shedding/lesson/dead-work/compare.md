2.000 request trong 2 giây, xử lý được khoảng 500 mỗi giây, khách chờ 300 ms:

| Cách | Khách được phục vụ | Làm thừa | p50 |
|---|---|---|---|
| Làm lần lượt | 276 | 1.724 | 157 ms |
| Bỏ request không kịp | 1.115 | 0 | 288 ms |
| Mới nhất trước | 1.050 | 0 | 22 ms |

Giảm **Request đến mỗi giây** xuống 400: ba cách như nhau. Bỏ bớt việc chỉ có ý nghĩa khi quá tải.

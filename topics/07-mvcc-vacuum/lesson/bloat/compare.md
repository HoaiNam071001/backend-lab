Lần đo mẫu, 10.000 dòng, sửa cả bảng 20 lượt:

| Cách | Lúc đầu | Lúc cuối | Đọc hết bảng |
|---|---|---|---|
| Tắt autovacuum | 1.384 KB | 28.656 KB | khoảng 1,3 ms |
| VACUUM đều | 1.384 KB | 2.760 KB | 0,5 ms |
| fillfactor 50 | 2.760 KB | 2.864 KB | 0,6 ms |

Hai điều cần để ý:

1. Bảng khỏe mạnh vẫn có **một ít** chỗ thừa. Gấp 1,2 đến 2 lần là bình thường, không cần chữa.
2. Ở đây cả bảng nằm trong RAM nên đọc chậm hơn có vài ms. Khi bảng lớn hơn RAM, mỗi trang rác là một lần đọc đĩa, chênh lệch lớn hơn nhiều.

500.000 dòng:

| Cách | Đứng lâu nhất | Migration mất | Request làm được |
|---|---|---|---|
| ALTER COLUMN TYPE | 1.184 ms | 1.086 ms | 93 |
| Cột mới, chép dần | 26 ms | 2.285 ms | 9.726 |

Bản thứ hai chậm hơn, dài hơn, nhiều bước hơn, và là bản đúng cho bảng có người dùng.

Thử đổi **Mỗi đợt chép** thành 50.000: ít đợt hơn nhưng mỗi đợt khóa các dòng của nó lâu hơn, ai sửa trúng những dòng đó phải chờ.

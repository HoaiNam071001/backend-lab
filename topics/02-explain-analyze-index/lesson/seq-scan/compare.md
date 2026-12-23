Nhìn cột **Trang phải đọc** cạnh **Trang của cả bảng**:

- Ép index: gấp khoảng 55 lần cả bảng.
- Seq scan: đúng bằng cả bảng.
- Covering index: khoảng một phần năm.

Rồi nhìn cột **Thời gian**: seq scan và covering ngang nhau. Đọc ít trang hơn không phải lúc nào cũng nhanh hơn khi mọi thứ đã nằm trong bộ nhớ.

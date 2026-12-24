| Thứ tự | Thời gian | Đơn mỗi giây |
|---|---|---|
| Dòng nóng trước | 1.815 ms | 55 |
| Dòng nóng sau cùng | 106 ms | 940 |

Hai bản chạy **đúng cùng những câu SQL**. Chỉ khác thứ tự.

Tăng **Mỗi bước mất** lên 20 ms: 6.961 ms so với 665 ms. Mỗi đơn đều dài hơn, nhưng chỉ bản đầu phải cộng dồn thời gian của **mọi** đơn.

| Cách | Object mỗi lần gọi | Bộ nhớ (1 triệu lần) | Thời gian mỗi lần |
|---|---|---|---|
| Trả con trỏ | 1 | 30,5 MB | 30 ns |
| Qua `any` | 1 | 30,5 MB | 35 ns |
| Trả giá trị | 0 | 0 | 1 ns |

Con số nano giây đổi theo máy. Cột "object mỗi lần gọi" thì không, nên đó là cột nên nhìn.

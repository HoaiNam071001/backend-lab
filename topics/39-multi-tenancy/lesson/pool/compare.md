| Cách | Đúng | Rỗng | Thấy đơn người khác |
|---|---|---|---|
| `SET` cả phiên | 270 | 0 | 30 |
| `SET LOCAL` trong transaction | 270 | 30 | 0 |

Cả hai đều có 30 request quên khai báo. Khác nhau ở chỗ quên thì **hỏng kiểu gì**.

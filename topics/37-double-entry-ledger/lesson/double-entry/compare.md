400 lần chuyển, 10 lần server chết, 14 lần code tính sai:

| Cách | Mất | Biết mất ở đâu |
|---|---|---|
| Hai UPDATE | 114.000 | Không |
| Trong transaction | 14.000 | Không |
| Bút toán kép | 0 | Bị chặn ngay lúc ghi |

Bỏ transaction đi thì cách 3 cũng hỏng. Bút toán kép **thêm vào** transaction, không thay thế nó.

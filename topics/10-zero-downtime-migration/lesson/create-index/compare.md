Bảng 1 triệu dòng:

| Cách | Index mất | INSERT chờ lâu nhất | Ghi được trong lúc đó |
|---|---|---|---|
| CREATE INDEX | 875 ms | 887 ms | 42 |
| CONCURRENTLY | 949 ms | 6 ms | 4.457 |

Ở đây hai cách mất thời gian gần bằng nhau, vì bảng nằm trong RAM và không có transaction dài nào. Ở production `CONCURRENTLY` thường lâu hơn rõ, vì nó phải **chờ mọi transaction đang mở kết thúc** trước khi hoàn tất. Lại một lý do nữa để không để transaction dài.

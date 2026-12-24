| Cách | Dòng bị lộ | Quên WHERE thì sao |
|---|---|---|
| Nhớ viết WHERE | 950 | Lộ hết |
| RLS + superuser | 950 | Lộ hết, mà tưởng là an toàn |
| RLS + role thường | 0 | Vẫn đúng |

Cả ba đều đọc được đủ 156 dòng của chính mình.

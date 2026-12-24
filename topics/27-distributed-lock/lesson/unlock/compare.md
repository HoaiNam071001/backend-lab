| Cách | Hai người cùng làm (trên 1.000 lần) |
|---|---|
| `DEL` thẳng | 524 |
| `GET` rồi `DEL` | 13 |
| Lua script | 0 |

A vẫn làm quá hạn 513 lần trong cả ba. Script chỉ ngăn A phá khóa của B, **không** ngăn được A và B cùng làm. Việc đó là của fencing token ở bài trước.

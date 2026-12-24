| Cách | Tuổi sau 50.000 transaction |
|---|---|
| Không vacuum | 50.001 |
| Có vacuum, có transaction bỏ quên | 50.000 |
| Vacuum, không ai cản | 0 |

Dòng 1 và dòng 2 gần như bằng nhau: bị cản thì VACUUM cũng như không.

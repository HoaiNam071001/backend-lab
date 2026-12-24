2.000 request/giây vào một kênh, 100/giây vào các kênh khác:

| Cách | Query cho kênh nóng | Kênh khác thành công | p99 |
|---|---|---|---|
| Mỗi request một query | 2.999 | 6% | 268 ms |
| Gộp | 72 | 100% | 21 ms |
| Gộp + cache 200 ms | 7 | 100% | 21 ms |

Từ dòng 1 sang dòng 2 là khác biệt giữa sập và sống, mà dữ liệu vẫn mới. Dòng 3 là để dành thêm sức.
